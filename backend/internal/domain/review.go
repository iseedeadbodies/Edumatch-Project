package domain

import (
	"fmt"
	"slices"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/models"
)

// ReviewCheck — всё, что нужно для проверки одной оценки peer review.
type ReviewCheck struct {
	ProjectStatus string
	ProjectOwner  string
	Members       []string // участники команды (студенты)
	ReviewerID    string
	RevieweeID    string
	SkillID       int
	AllowedSkills []int // навыки роли, которую занимал оцениваемый
	Score         int
	MaxScore      int
}

// CheckPeerReview проверяет правила peer review:
// только после завершения проекта, нельзя оценить себя, нельзя оценить чужую команду,
// оценивается навык, который требовался на роли участника.
func CheckPeerReview(c ReviewCheck) error {
	if c.ProjectStatus != models.ProjectCompleted {
		return apperr.Unprocessable("оценивать участников можно только после завершения проекта")
	}
	if c.ReviewerID == c.RevieweeID {
		return apperr.Unprocessable("нельзя оценить самого себя")
	}
	if c.ReviewerID != c.ProjectOwner && !slices.Contains(c.Members, c.ReviewerID) {
		return apperr.Forbidden("оценивать могут только участники команды этого проекта")
	}
	if !slices.Contains(c.Members, c.RevieweeID) {
		return apperr.Forbidden("можно оценивать только участников своей команды")
	}
	if !slices.Contains(c.AllowedSkills, c.SkillID) {
		return apperr.BadRequest("этот навык не требовался на роли участника")
	}
	if c.Score < 1 || c.Score > c.MaxScore {
		return apperr.BadRequest(fmt.Sprintf("оценка должна быть от 1 до %d", c.MaxScore))
	}
	return nil
}

// SkillConfirmedByReviews — подтверждается ли навык по итогам оценок.
func SkillConfirmedByReviews(avg float64, count int, minScore float64, minCount int) bool {
	return count >= minCount && avg >= minScore
}
