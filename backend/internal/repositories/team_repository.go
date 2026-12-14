package repositories

import (
	"context"

	"github.com/edumatch/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TeamRepository — утверждённый состав команд проектов.
type TeamRepository struct {
	db *pgxpool.Pool
}

func NewTeamRepository(db *pgxpool.Pool) *TeamRepository { return &TeamRepository{db: db} }

func (r *TeamRepository) Team(ctx context.Context, projectID string) ([]models.TeamMember, error) {
	rows, err := r.db.Query(ctx, `SELECT tm.project_id, tm.user_id, u.full_name, tm.role_id, pr.title, tm.joined_at
		FROM team_members tm JOIN users u ON u.id = tm.user_id JOIN project_roles pr ON pr.id = tm.role_id
		WHERE tm.project_id = $1 ORDER BY pr.title, u.full_name`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.TeamMember
	for rows.Next() {
		var m models.TeamMember
		if err := rows.Scan(&m.ProjectID, &m.UserID, &m.FullName, &m.RoleID, &m.RoleTitle, &m.JoinedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return orEmpty(out), rows.Err()
}

// IsParticipant — пользователь автор проекта или участник команды.
func (r *TeamRepository) IsParticipant(ctx context.Context, projectID, userID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM projects WHERE id=$1 AND owner_id=$2)
		OR EXISTS (SELECT 1 FROM team_members WHERE project_id=$1 AND user_id=$2)`, projectID, userID).Scan(&ok)
	return ok, err
}

func (r *TeamRepository) IsMember(ctx context.Context, projectID, userID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM team_members WHERE project_id=$1 AND user_id=$2)`,
		projectID, userID).Scan(&ok)
	return ok, err
}

func (r *TeamRepository) RemoveMember(ctx context.Context, projectID, userID string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM team_members WHERE project_id=$1 AND user_id=$2`, projectID, userID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}
