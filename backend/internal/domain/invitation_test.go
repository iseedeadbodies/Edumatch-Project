package domain

import (
	"net/http"
	"testing"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/models"
)

func invite(kind string) *models.Invitation {
	return &models.Invitation{Kind: kind, Status: models.InvitationPending, UserID: "student", OwnerID: "owner"}
}

func status(t *testing.T, err error) int {
	t.Helper()
	e, ok := apperr.As(err)
	if !ok {
		t.Fatalf("ожидали apperr, получили %v", err)
	}
	return e.Status
}

func TestResolveInvitation_StudentAcceptsInvite(t *testing.T) {
	next, err := ResolveInvitation(invite(models.KindInvite), "student", models.RoleStudent, ActionAccept)
	if err != nil || next != models.InvitationAccepted {
		t.Fatalf("студент должен принять приглашение: %v %v", next, err)
	}
}

func TestResolveInvitation_OwnerCannotAcceptOwnInvite(t *testing.T) {
	_, err := ResolveInvitation(invite(models.KindInvite), "owner", models.RoleAuthor, ActionAccept)
	if status(t, err) != http.StatusForbidden {
		t.Fatal("автор не может принять приглашение за студента")
	}
}

func TestResolveInvitation_OwnerAcceptsApplication(t *testing.T) {
	next, err := ResolveInvitation(invite(models.KindApplication), "owner", models.RoleAuthor, ActionAccept)
	if err != nil || next != models.InvitationAccepted {
		t.Fatalf("автор должен принять отклик: %v %v", next, err)
	}
	if _, err := ResolveInvitation(invite(models.KindApplication), "student", models.RoleStudent, ActionAccept); status(t, err) != http.StatusForbidden {
		t.Fatal("студент не может сам принять свой отклик")
	}
}

func TestResolveInvitation_StrangerForbidden(t *testing.T) {
	_, err := ResolveInvitation(invite(models.KindInvite), "stranger", models.RoleStudent, ActionDecline)
	if status(t, err) != http.StatusForbidden {
		t.Fatal("посторонний не может отвечать на приглашение")
	}
}

func TestResolveInvitation_AlreadyAnswered(t *testing.T) {
	inv := invite(models.KindInvite)
	inv.Status = models.InvitationDeclined
	_, err := ResolveInvitation(inv, "student", models.RoleStudent, ActionAccept)
	if status(t, err) != http.StatusUnprocessableEntity {
		t.Fatal("нельзя повторно ответить на приглашение")
	}
}

func TestCheckCanJoin(t *testing.T) {
	p := &models.Project{ID: "p", OwnerID: "owner", Status: models.ProjectRecruiting}
	role := &models.ProjectRole{ProjectID: "p", Title: "Dev", Slots: 1}
	if err := CheckCanJoin(p, role, "s", models.RoleStudent, false); err != nil {
		t.Fatalf("студента можно пригласить: %v", err)
	}
	full := &models.ProjectRole{ProjectID: "p", Title: "Dev", Slots: 1, Filled: 1}
	if status(t, CheckCanJoin(p, full, "s", models.RoleStudent, false)) != http.StatusUnprocessableEntity {
		t.Error("на занятую роль приглашать нельзя")
	}
	if status(t, CheckCanJoin(p, role, "s", models.RoleStudent, true)) != http.StatusConflict {
		t.Error("участника команды нельзя пригласить повторно")
	}
	closed := &models.Project{ID: "p", OwnerID: "owner", Status: models.ProjectInProgress}
	if status(t, CheckCanJoin(closed, role, "s", models.RoleStudent, false)) != http.StatusUnprocessableEntity {
		t.Error("после закрытия набора приглашать нельзя")
	}
}
