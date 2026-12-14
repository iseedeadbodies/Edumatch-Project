package domain

import (
	"net/http"
	"testing"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/models"
)

func TestProjectTransitions_Allowed(t *testing.T) {
	cases := [][2]string{
		{models.ProjectDraft, models.ProjectRecruiting},
		{models.ProjectRecruiting, models.ProjectInProgress},
		{models.ProjectInProgress, models.ProjectCompleted},
		{models.ProjectRecruiting, models.ProjectCancelled},
	}
	for _, c := range cases {
		if err := CheckProjectTransition(c[0], c[1]); err != nil {
			t.Errorf("%s → %s: ожидали разрешённый переход, получили %v", c[0], c[1], err)
		}
	}
}

func TestProjectTransitions_Forbidden(t *testing.T) {
	cases := [][2]string{
		{models.ProjectDraft, models.ProjectCompleted},      // нельзя перепрыгнуть этапы
		{models.ProjectCompleted, models.ProjectRecruiting}, // завершённый проект не открыть снова
		{models.ProjectCancelled, models.ProjectInProgress},
		{models.ProjectInProgress, models.ProjectRecruiting},
	}
	for _, c := range cases {
		err := CheckProjectTransition(c[0], c[1])
		e, ok := apperr.As(err)
		if !ok || e.Status != http.StatusUnprocessableEntity {
			t.Errorf("%s → %s: ожидали 422, получили %v", c[0], c[1], err)
		}
	}
}

func TestProjectTransitions_UnknownStatus(t *testing.T) {
	e, ok := apperr.As(CheckProjectTransition(models.ProjectDraft, "archived"))
	if !ok || e.Status != http.StatusBadRequest {
		t.Fatalf("ожидали 400 для неизвестного статуса, получили %v", e)
	}
}

func TestCanEditProject(t *testing.T) {
	p := &models.Project{OwnerID: "owner"}
	if !CanEditProject(p, "owner", models.RoleAuthor) {
		t.Error("автор должен редактировать свой проект")
	}
	if !CanEditProject(p, "someone", models.RoleAdmin) {
		t.Error("администратор должен редактировать любой проект")
	}
	if CanEditProject(p, "other", models.RoleAuthor) {
		t.Error("чужой автор не должен редактировать проект")
	}
}
