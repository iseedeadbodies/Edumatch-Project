package domain

import (
	"net/http"
	"testing"

	"github.com/edumatch/backend/internal/models"
)

func validReview() ReviewCheck {
	return ReviewCheck{
		ProjectStatus: models.ProjectCompleted, ProjectOwner: "owner", Members: []string{"a", "b"},
		ReviewerID: "a", RevieweeID: "b", SkillID: 1, AllowedSkills: []int{1, 2}, Score: 5, MaxScore: 5,
	}
}

func TestPeerReview_Valid(t *testing.T) {
	if err := CheckPeerReview(validReview()); err != nil {
		t.Fatalf("корректная оценка отклонена: %v", err)
	}
	c := validReview()
	c.ReviewerID = "owner" // автор проекта тоже может оценить участника
	if err := CheckPeerReview(c); err != nil {
		t.Fatalf("автор должен иметь право оценить участника: %v", err)
	}
}

func TestPeerReview_CannotReviewSelf(t *testing.T) {
	c := validReview()
	c.RevieweeID = "a"
	if status(t, CheckPeerReview(c)) != http.StatusUnprocessableEntity {
		t.Fatal("оценка самого себя должна запрещаться")
	}
}

func TestPeerReview_CannotReviewOtherTeam(t *testing.T) {
	c := validReview()
	c.RevieweeID = "stranger"
	if status(t, CheckPeerReview(c)) != http.StatusForbidden {
		t.Fatal("нельзя оценить человека из чужой команды")
	}
	c = validReview()
	c.ReviewerID = "outsider"
	if status(t, CheckPeerReview(c)) != http.StatusForbidden {
		t.Fatal("посторонний не может оценивать команду")
	}
}

func TestPeerReview_OnlyAfterCompletion(t *testing.T) {
	c := validReview()
	c.ProjectStatus = models.ProjectInProgress
	if status(t, CheckPeerReview(c)) != http.StatusUnprocessableEntity {
		t.Fatal("до завершения проекта оценивать нельзя")
	}
}

func TestPeerReview_SkillMustBelongToRole(t *testing.T) {
	c := validReview()
	c.SkillID = 99
	if status(t, CheckPeerReview(c)) != http.StatusBadRequest {
		t.Fatal("нельзя оценить навык, не относящийся к роли")
	}
}

func TestSkillConfirmedByReviews(t *testing.T) {
	if !SkillConfirmedByReviews(4.5, 2, 4, 1) {
		t.Error("средняя 4.5 при пороге 4 должна подтверждать навык")
	}
	if SkillConfirmedByReviews(3.5, 3, 4, 1) {
		t.Error("средняя ниже порога не подтверждает навык")
	}
	if SkillConfirmedByReviews(5, 1, 4, 2) {
		t.Error("недостаточно оценок для подтверждения")
	}
}
