package repositories

import (
	"context"

	"github.com/edumatch/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MessageRepository struct {
	db *pgxpool.Pool
}

func NewMessageRepository(db *pgxpool.Pool) *MessageRepository { return &MessageRepository{db: db} }

func (r *MessageRepository) Create(ctx context.Context, projectID, userID, content string) (*models.Message, error) {
	m := models.Message{ProjectID: projectID, UserID: userID, Content: content}
	err := r.db.QueryRow(ctx, `WITH ins AS (
			INSERT INTO messages (project_id, user_id, content) VALUES ($1, $2, $3) RETURNING id, created_at)
		SELECT ins.id, ins.created_at, u.full_name FROM ins, users u WHERE u.id = $2`,
		projectID, userID, content).Scan(&m.ID, &m.CreatedAt, &m.UserName)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *MessageRepository) GetByProject(ctx context.Context, projectID string, limit int) ([]models.Message, error) {
	rows, err := r.db.Query(ctx, `SELECT * FROM (
			SELECT m.id, m.project_id, m.user_id, u.full_name, m.content, m.created_at
			FROM messages m JOIN users u ON u.id = m.user_id
			WHERE m.project_id = $1 ORDER BY m.created_at DESC LIMIT $2) t
		ORDER BY created_at`, projectID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Message
	for rows.Next() {
		var m models.Message
		if err := rows.Scan(&m.ID, &m.ProjectID, &m.UserID, &m.UserName, &m.Content, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return orEmpty(out), rows.Err()
}
