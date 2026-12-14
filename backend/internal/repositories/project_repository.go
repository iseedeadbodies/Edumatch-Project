package repositories

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/edumatch/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProjectRepository struct {
	db *pgxpool.Pool
}

func NewProjectRepository(db *pgxpool.Pool) *ProjectRepository { return &ProjectRepository{db: db} }

const projectColumns = `p.id, p.owner_id, o.full_name, p.title, p.description, p.status,
	p.starts_on, p.deadline, p.created_at, p.updated_at`

func scanProject(row pgx.Row) (*models.Project, error) {
	var p models.Project
	err := row.Scan(&p.ID, &p.OwnerID, &p.OwnerName, &p.Title, &p.Description, &p.Status,
		&p.StartsOn, &p.Deadline, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	p.Roles = []models.ProjectRole{}
	return &p, nil
}

func (r *ProjectRepository) Create(ctx context.Context, p *models.Project) error {
	return r.db.QueryRow(ctx, `INSERT INTO projects (owner_id, title, description, status, starts_on, deadline)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at, updated_at`,
		p.OwnerID, p.Title, p.Description, p.Status, p.StartsOn, p.Deadline).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (r *ProjectRepository) GetByID(ctx context.Context, id string) (*models.Project, error) {
	return scanProject(r.db.QueryRow(ctx, `SELECT `+projectColumns+`
		FROM projects p JOIN users o ON o.id = p.owner_id WHERE p.id = $1`, id))
}

// ProjectFilter — параметры поиска проектов.
type ProjectFilter struct {
	Query    string // по названию и описанию
	Status   string
	Skill    string // проекты, где какой-то роли нужен этот навык
	OwnerID  string
	MemberID string // проекты, где пользователь — участник или автор
	ViewerID string // если задан, черновики видны только их автору
	Limit    int
	Offset   int
}

func (r *ProjectRepository) List(ctx context.Context, f ProjectFilter) ([]models.Project, int, error) {
	var (
		where []string
		args  []any
	)
	arg := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }
	if f.Query != "" {
		p := arg("%" + f.Query + "%")
		where = append(where, fmt.Sprintf("(p.title ILIKE %s OR p.description ILIKE %s)", p, p))
	}
	if f.Status != "" {
		where = append(where, "p.status = "+arg(f.Status))
	}
	if f.Skill != "" {
		where = append(where, `EXISTS (SELECT 1 FROM project_roles pr
			JOIN role_requirements rr ON rr.role_id = pr.id JOIN skills s ON s.id = rr.skill_id
			WHERE pr.project_id = p.id AND lower(s.name) = lower(`+arg(f.Skill)+`))`)
	}
	if f.OwnerID != "" {
		where = append(where, "p.owner_id = "+arg(f.OwnerID))
	}
	if f.MemberID != "" {
		m := arg(f.MemberID)
		where = append(where, fmt.Sprintf(`(p.owner_id = %s OR EXISTS (SELECT 1 FROM team_members tm
			WHERE tm.project_id = p.id AND tm.user_id = %s))`, m, m))
	}
	if f.ViewerID != "" {
		where = append(where, "(p.status <> 'draft' OR p.owner_id = "+arg(f.ViewerID)+")")
	}
	cond := ""
	if len(where) > 0 {
		cond = " WHERE " + strings.Join(where, " AND ")
	}
	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM projects p`+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	q := `SELECT ` + projectColumns + ` FROM projects p JOIN users o ON o.id = p.owner_id` + cond +
		` ORDER BY p.created_at DESC LIMIT ` + arg(f.Limit) + ` OFFSET ` + arg(f.Offset)
	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []models.Project
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *p)
	}
	return orEmpty(out), total, rows.Err()
}

func (r *ProjectRepository) Update(ctx context.Context, p *models.Project) error {
	tag, err := r.db.Exec(ctx, `UPDATE projects SET title=$1, description=$2, starts_on=$3, deadline=$4,
		updated_at=now() WHERE id=$5`, p.Title, p.Description, p.StartsOn, p.Deadline, p.ID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// UpdateStatus меняет статус, только если он всё ещё равен from (защита от гонок).
func (r *ProjectRepository) UpdateStatus(ctx context.Context, id, from, to string) error {
	tag, err := r.db.Exec(ctx, `UPDATE projects SET status=$1, updated_at=now() WHERE id=$2 AND status=$3`, to, id, from)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *ProjectRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM projects WHERE id=$1`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// ---- роли проекта ----

const roleColumns = `r.id, r.project_id, r.title, r.description, r.hours_per_week, r.slots,
	(SELECT count(*) FROM team_members tm WHERE tm.role_id = r.id)`

func scanRole(row pgx.Row) (*models.ProjectRole, error) {
	var role models.ProjectRole
	err := row.Scan(&role.ID, &role.ProjectID, &role.Title, &role.Description, &role.HoursPerWeek, &role.Slots, &role.Filled)
	if err != nil {
		return nil, notFound(err)
	}
	role.Requirements = []models.RoleRequirement{}
	return &role, nil
}

// Roles возвращает роли проекта вместе с требованиями к навыкам.
func (r *ProjectRepository) Roles(ctx context.Context, projectID string) ([]models.ProjectRole, error) {
	rows, err := r.db.Query(ctx, `SELECT `+roleColumns+` FROM project_roles r
		WHERE r.project_id=$1 ORDER BY r.created_at`, projectID)
	if err != nil {
		return nil, err
	}
	var roles []models.ProjectRole
	for rows.Next() {
		role, err := scanRole(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		roles = append(roles, *role)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	reqs, err := r.requirements(ctx, `pr.project_id = $1`, projectID)
	if err != nil {
		return nil, err
	}
	for i := range roles {
		if rs, ok := reqs[roles[i].ID]; ok {
			roles[i].Requirements = rs
		}
	}
	return orEmpty(roles), nil
}

func (r *ProjectRepository) GetRole(ctx context.Context, roleID string) (*models.ProjectRole, error) {
	role, err := scanRole(r.db.QueryRow(ctx, `SELECT `+roleColumns+` FROM project_roles r WHERE r.id=$1`, roleID))
	if err != nil {
		return nil, err
	}
	reqs, err := r.requirements(ctx, `pr.id = $1`, roleID)
	if err != nil {
		return nil, err
	}
	if rs, ok := reqs[role.ID]; ok {
		role.Requirements = rs
	}
	return role, nil
}

func (r *ProjectRepository) requirements(ctx context.Context, cond string, arg any) (map[string][]models.RoleRequirement, error) {
	rows, err := r.db.Query(ctx, `SELECT rr.role_id, rr.skill_id, s.name, rr.min_level, rr.weight
		FROM role_requirements rr JOIN skills s ON s.id = rr.skill_id
		JOIN project_roles pr ON pr.id = rr.role_id
		WHERE `+cond+` ORDER BY rr.weight DESC, s.name`, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]models.RoleRequirement{}
	for rows.Next() {
		var roleID string
		var q models.RoleRequirement
		if err := rows.Scan(&roleID, &q.SkillID, &q.SkillName, &q.MinLevel, &q.Weight); err != nil {
			return nil, err
		}
		out[roleID] = append(out[roleID], q)
	}
	return out, rows.Err()
}

// SaveRole создаёт или обновляет роль и полностью заменяет её требования (в одной транзакции).
func (r *ProjectRepository) SaveRole(ctx context.Context, role *models.ProjectRole) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if role.ID == "" {
		err = tx.QueryRow(ctx, `INSERT INTO project_roles (project_id, title, description, hours_per_week, slots)
			VALUES ($1, $2, $3, $4, $5) RETURNING id`,
			role.ProjectID, role.Title, role.Description, role.HoursPerWeek, role.Slots).Scan(&role.ID)
	} else {
		var tag interface{ RowsAffected() int64 }
		tag, err = tx.Exec(ctx, `UPDATE project_roles SET title=$1, description=$2, hours_per_week=$3, slots=$4
			WHERE id=$5 AND project_id=$6`, role.Title, role.Description, role.HoursPerWeek, role.Slots, role.ID, role.ProjectID)
		if err == nil && tag.RowsAffected() == 0 {
			return ErrNotFound
		}
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM role_requirements WHERE role_id=$1`, role.ID); err != nil {
		return err
	}
	for _, q := range role.Requirements {
		if _, err := tx.Exec(ctx, `INSERT INTO role_requirements (role_id, skill_id, min_level, weight)
			VALUES ($1, $2, $3, $4)`, role.ID, q.SkillID, q.MinLevel, q.Weight); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *ProjectRepository) DeleteRole(ctx context.Context, projectID, roleID string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM project_roles WHERE id=$1 AND project_id=$2`, roleID, projectID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// WithDeadlineBetween — активные проекты, дедлайн которых попадает в интервал (для напоминаний).
func (r *ProjectRepository) WithDeadlineBetween(ctx context.Context, from, to time.Time) ([]models.Project, error) {
	rows, err := r.db.Query(ctx, `SELECT `+projectColumns+` FROM projects p JOIN users o ON o.id = p.owner_id
		WHERE p.status IN ('recruiting', 'in_progress') AND p.deadline >= $1::date AND p.deadline <= $2::date`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Project
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return orEmpty(out), rows.Err()
}
