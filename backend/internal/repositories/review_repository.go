package repositories

import (
	"context"

	"github.com/edumatch/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ReviewRepository struct {
	db *pgxpool.Pool
}

func NewReviewRepository(db *pgxpool.Pool) *ReviewRepository { return &ReviewRepository{db: db} }

// Create сохраняет оценку. Повторная оценка того же навыка того же участника
// отклоняется уникальным ключом в БД (IsUniqueViolation).
func (r *ReviewRepository) Create(ctx context.Context, rv *models.PeerReview) error {
	return r.db.QueryRow(ctx, `INSERT INTO peer_reviews (project_id, reviewer_id, reviewee_id, skill_id, score, comment)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at`,
		rv.ProjectID, rv.ReviewerID, rv.RevieweeID, rv.SkillID, rv.Score, rv.Comment).Scan(&rv.ID, &rv.CreatedAt)
}

func (r *ReviewRepository) ByProject(ctx context.Context, projectID string) ([]models.PeerReview, error) {
	rows, err := r.db.Query(ctx, `SELECT pr.id, pr.project_id, pr.reviewer_id, a.full_name, pr.reviewee_id, b.full_name,
			pr.skill_id, s.name, pr.score, pr.comment, pr.created_at
		FROM peer_reviews pr
		JOIN users a ON a.id = pr.reviewer_id JOIN users b ON b.id = pr.reviewee_id
		JOIN skills s ON s.id = pr.skill_id
		WHERE pr.project_id = $1 ORDER BY pr.created_at DESC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.PeerReview
	for rows.Next() {
		var v models.PeerReview
		if err := rows.Scan(&v.ID, &v.ProjectID, &v.ReviewerID, &v.ReviewerName, &v.RevieweeID, &v.RevieweeName,
			&v.SkillID, &v.Skill, &v.Score, &v.Comment, &v.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return orEmpty(out), rows.Err()
}

// Stats — средняя оценка и число оценок навыка пользователя по всем проектам.
func (r *ReviewRepository) Stats(ctx context.Context, userID string, skillID int) (float64, int, error) {
	var avg float64
	var count int
	err := r.db.QueryRow(ctx, `SELECT COALESCE(avg(score), 0), count(*) FROM peer_reviews
		WHERE reviewee_id=$1 AND skill_id=$2`, userID, skillID).Scan(&avg, &count)
	return avg, count, err
}
