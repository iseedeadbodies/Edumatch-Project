package repositories

import (
	"context"
	"fmt"
	"strings"

	"github.com/edumatch/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository { return &UserRepository{db: db} }

const userColumns = `u.id, u.email, u.password_hash, u.full_name, u.role, u.university, u.course,
	u.about_me, u.github_url, u.portfolio_url, u.hours_per_week, u.telegram_chat_id,
	u.notifications_enabled, u.created_at`

func scanUser(row pgx.Row) (*models.User, error) {
	var u models.User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.Role, &u.University, &u.Course,
		&u.AboutMe, &u.GithubURL, &u.PortfolioURL, &u.HoursPerWeek, &u.TelegramChatID,
		&u.NotificationsEnabled, &u.CreatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	u.TelegramLinked = u.TelegramChatID != nil
	return &u, nil
}

func (r *UserRepository) Create(ctx context.Context, u *models.User) (string, error) {
	var id string
	err := r.db.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, full_name, role) VALUES ($1, $2, $3, $4) RETURNING id`,
		u.Email, u.PasswordHash, u.FullName, u.Role).Scan(&id)
	return id, err
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	return scanUser(r.db.QueryRow(ctx, `SELECT `+userColumns+` FROM users u WHERE lower(u.email) = lower($1)`, email))
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	return scanUser(r.db.QueryRow(ctx, `SELECT `+userColumns+` FROM users u WHERE u.id = $1`, id))
}

func (r *UserRepository) GetByTelegramChat(ctx context.Context, chatID int64) (*models.User, error) {
	return scanUser(r.db.QueryRow(ctx, `SELECT `+userColumns+` FROM users u WHERE u.telegram_chat_id = $1`, chatID))
}

func (r *UserRepository) UpdateProfile(ctx context.Context, u *models.User) error {
	_, err := r.db.Exec(ctx, `UPDATE users SET full_name=$1, university=$2, course=$3, about_me=$4,
		github_url=$5, portfolio_url=$6, hours_per_week=$7 WHERE id=$8`,
		u.FullName, u.University, u.Course, u.AboutMe, u.GithubURL, u.PortfolioURL, u.HoursPerWeek, u.ID)
	return err
}

func (r *UserRepository) UpdateRole(ctx context.Context, id, role string) error {
	tag, err := r.db.Exec(ctx, `UPDATE users SET role=$1 WHERE id=$2`, role, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *UserRepository) SetNotifications(ctx context.Context, id string, enabled bool) error {
	_, err := r.db.Exec(ctx, `UPDATE users SET notifications_enabled=$1 WHERE id=$2`, enabled, id)
	return err
}

func (r *UserRepository) SetTelegramChat(ctx context.Context, id string, chatID *int64) error {
	_, err := r.db.Exec(ctx, `UPDATE users SET telegram_chat_id=$1 WHERE id=$2`, chatID, id)
	return err
}

// UserFilter — параметры поиска пользователей.
type UserFilter struct {
	Query        string // имя, вуз или email
	Role         string
	Skill        string
	MinLevel     int
	VerifiedOnly bool
	Limit        int
}

func (r *UserRepository) List(ctx context.Context, f UserFilter) ([]models.User, error) {
	var (
		where []string
		args  []any
	)
	arg := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }
	if f.Query != "" {
		p := arg("%" + f.Query + "%")
		where = append(where, fmt.Sprintf("(u.full_name ILIKE %s OR u.university ILIKE %s OR u.email ILIKE %s)", p, p, p))
	}
	if f.Role != "" {
		where = append(where, "u.role = "+arg(f.Role))
	}
	if f.Skill != "" {
		cond := fmt.Sprintf(`EXISTS (SELECT 1 FROM user_skills us JOIN skills s ON s.id = us.skill_id
			WHERE us.user_id = u.id AND lower(s.name) = lower(%s) AND us.level >= %s`, arg(f.Skill), arg(f.MinLevel))
		if f.VerifiedOnly {
			cond += " AND us.verified"
		}
		where = append(where, cond+")")
	}
	q := `SELECT ` + userColumns + ` FROM users u`
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	q += " ORDER BY u.full_name LIMIT " + arg(f.Limit)
	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []models.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, *u)
	}
	return orEmpty(users), rows.Err()
}

// ---- навыки ----

func (r *UserRepository) SkillCatalog(ctx context.Context) ([]models.Skill, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name FROM skills ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Skill
	for rows.Next() {
		var s models.Skill
		if err := rows.Scan(&s.ID, &s.Name); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return orEmpty(out), rows.Err()
}

// EnsureSkill возвращает id навыка по названию (без учёта регистра), создавая его при необходимости.
func (r *UserRepository) EnsureSkill(ctx context.Context, name string) (models.Skill, error) {
	s := models.Skill{Name: name}
	err := r.db.QueryRow(ctx, `SELECT id, name FROM skills WHERE lower(name) = lower($1)`, name).Scan(&s.ID, &s.Name)
	if err == nil {
		return s, nil
	}
	if err != pgx.ErrNoRows {
		return s, err
	}
	err = r.db.QueryRow(ctx, `INSERT INTO skills (name) VALUES ($1)
		ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id`, name).Scan(&s.ID)
	return s, err
}

func (r *UserRepository) GetSkill(ctx context.Context, id int) (models.Skill, error) {
	s := models.Skill{ID: id}
	err := r.db.QueryRow(ctx, `SELECT name FROM skills WHERE id=$1`, id).Scan(&s.Name)
	return s, notFound(err)
}

// UpsertUserSkill сохраняет навык. Если изменились уровень или доказательство, подтверждение сбрасывается.
func (r *UserRepository) UpsertUserSkill(ctx context.Context, s models.UserSkill) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO user_skills (user_id, skill_id, level, evidence_type, evidence_url, verified, verified_at)
		VALUES ($1, $2, $3, $4, $5, false, NULL)
		ON CONFLICT (user_id, skill_id) DO UPDATE SET
			level = EXCLUDED.level,
			evidence_type = EXCLUDED.evidence_type,
			evidence_url = EXCLUDED.evidence_url,
			verified = user_skills.verified AND user_skills.level = EXCLUDED.level
			           AND user_skills.evidence_type = EXCLUDED.evidence_type
			           AND user_skills.evidence_url = EXCLUDED.evidence_url,
			verified_at = CASE WHEN user_skills.level = EXCLUDED.level
			                    AND user_skills.evidence_type = EXCLUDED.evidence_type
			                    AND user_skills.evidence_url = EXCLUDED.evidence_url
			               THEN user_skills.verified_at END`,
		s.UserID, s.SkillID, s.Level, s.EvidenceType, s.EvidenceURL)
	return err
}

func (r *UserRepository) DeleteUserSkill(ctx context.Context, userID string, skillID int) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM user_skills WHERE user_id=$1 AND skill_id=$2`, userID, skillID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// VerifySkill отмечает навык подтверждённым. Если навыка не было в профиле, он создаётся с уровнем level.
func (r *UserRepository) VerifySkill(ctx context.Context, userID string, skillID, level int, evidenceType string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO user_skills (user_id, skill_id, level, evidence_type, verified, verified_at)
		VALUES ($1, $2, $3, $4, true, now())
		ON CONFLICT (user_id, skill_id) DO UPDATE SET
			verified = true, verified_at = now(),
			evidence_type = CASE WHEN user_skills.verified THEN user_skills.evidence_type
			                     ELSE EXCLUDED.evidence_type END`,
		userID, skillID, level, evidenceType)
	return err
}

func (r *UserRepository) RejectSkillEvidence(ctx context.Context, userID string, skillID int) error {
	tag, err := r.db.Exec(ctx, `UPDATE user_skills SET evidence_type='', evidence_url='', verified=false, verified_at=NULL
		WHERE user_id=$1 AND skill_id=$2`, userID, skillID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *UserRepository) GetUserSkill(ctx context.Context, userID string, skillID int) (*models.UserSkill, error) {
	var s models.UserSkill
	err := r.db.QueryRow(ctx, `SELECT us.user_id, us.skill_id, sk.name, us.level, us.evidence_type, us.evidence_url,
		us.verified, us.verified_at FROM user_skills us JOIN skills sk ON sk.id = us.skill_id
		WHERE us.user_id=$1 AND us.skill_id=$2`, userID, skillID).
		Scan(&s.UserID, &s.SkillID, &s.SkillName, &s.Level, &s.EvidenceType, &s.EvidenceURL, &s.Verified, &s.VerifiedAt)
	if err != nil {
		return nil, notFound(err)
	}
	return &s, nil
}

// SkillsByUsers загружает навыки сразу для нескольких пользователей одним запросом.
func (r *UserRepository) SkillsByUsers(ctx context.Context, userIDs []string) (map[string][]models.UserSkill, error) {
	out := map[string][]models.UserSkill{}
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.db.Query(ctx, `SELECT us.user_id, us.skill_id, sk.name, us.level, us.evidence_type,
		us.evidence_url, us.verified, us.verified_at
		FROM user_skills us JOIN skills sk ON sk.id = us.skill_id
		WHERE us.user_id = ANY($1) ORDER BY us.level DESC, sk.name`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var s models.UserSkill
		if err := rows.Scan(&s.UserID, &s.SkillID, &s.SkillName, &s.Level, &s.EvidenceType,
			&s.EvidenceURL, &s.Verified, &s.VerifiedAt); err != nil {
			return nil, err
		}
		out[s.UserID] = append(out[s.UserID], s)
	}
	return out, rows.Err()
}

// PendingVerifications — навыки с приложенным доказательством, которые ещё не проверил куратор.
func (r *UserRepository) PendingVerifications(ctx context.Context) ([]models.UserSkill, error) {
	rows, err := r.db.Query(ctx, `SELECT us.user_id, u.full_name, us.skill_id, sk.name, us.level,
		us.evidence_type, us.evidence_url
		FROM user_skills us JOIN skills sk ON sk.id = us.skill_id JOIN users u ON u.id = us.user_id
		WHERE NOT us.verified AND us.evidence_type IN ('github', 'portfolio', 'certificate')
		ORDER BY u.full_name, sk.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.UserSkill
	for rows.Next() {
		var s models.UserSkill
		if err := rows.Scan(&s.UserID, &s.UserName, &s.SkillID, &s.SkillName, &s.Level, &s.EvidenceType, &s.EvidenceURL); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return orEmpty(out), rows.Err()
}

// ---- портфолио ----

func (r *UserRepository) Portfolio(ctx context.Context, userID string) ([]models.PortfolioItem, error) {
	rows, err := r.db.Query(ctx, `SELECT id, user_id, title, url, description, created_at
		FROM portfolio_items WHERE user_id=$1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.PortfolioItem
	for rows.Next() {
		var p models.PortfolioItem
		if err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.URL, &p.Description, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return orEmpty(out), rows.Err()
}

func (r *UserRepository) AddPortfolioItem(ctx context.Context, p *models.PortfolioItem) error {
	return r.db.QueryRow(ctx, `INSERT INTO portfolio_items (user_id, title, url, description)
		VALUES ($1, $2, $3, $4) RETURNING id, created_at`, p.UserID, p.Title, p.URL, p.Description).
		Scan(&p.ID, &p.CreatedAt)
}

func (r *UserRepository) UpdatePortfolioItem(ctx context.Context, p *models.PortfolioItem) error {
	tag, err := r.db.Exec(ctx, `UPDATE portfolio_items SET title=$1, url=$2, description=$3
		WHERE id=$4 AND user_id=$5`, p.Title, p.URL, p.Description, p.ID, p.UserID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *UserRepository) DeletePortfolioItem(ctx context.Context, userID, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM portfolio_items WHERE id=$1 AND user_id=$2`, id, userID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// Students — все студенты, кроме исключённых (кандидаты для подбора).
func (r *UserRepository) Students(ctx context.Context, exclude []string) ([]models.User, error) {
	rows, err := r.db.Query(ctx, `SELECT `+userColumns+` FROM users u
		WHERE u.role = 'student' AND NOT (u.id = ANY($1)) ORDER BY u.full_name`, exclude)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return orEmpty(out), rows.Err()
}
