package domain

import (
	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/models"
)

// Действия над приглашением/откликом.
const (
	ActionAccept  = "accept"
	ActionDecline = "decline"
	ActionCancel  = "cancel"
)

var actionResult = map[string]string{
	ActionAccept:  models.InvitationAccepted,
	ActionDecline: models.InvitationDeclined,
	ActionCancel:  models.InvitationCancelled,
}

var invitationStatusTitles = map[string]string{
	models.InvitationPending:   "ожидает ответа",
	models.InvitationAccepted:  "принято",
	models.InvitationDeclined:  "отклонено",
	models.InvitationCancelled: "отменено",
}

func InvitationStatusTitle(s string) string { return invitationStatusTitles[s] }

// ResolveInvitation — машина состояний приглашения: pending → accepted | declined | cancelled.
// Кто может действовать:
//   - приглашение (invite): принять/отклонить — приглашённый студент, отменить — автор проекта;
//   - отклик (application): принять/отклонить — автор проекта, отменить — сам студент.
//
// Администратор действует за автора проекта.
func ResolveInvitation(inv *models.Invitation, actorID, actorRole, action string) (string, error) {
	next, ok := actionResult[action]
	if !ok {
		return "", apperr.BadRequest("неизвестное действие с приглашением")
	}
	if inv.Status != models.InvitationPending {
		return "", apperr.Unprocessable("на это уже ответили: статус «" + InvitationStatusTitle(inv.Status) + "»")
	}
	isStudent := actorID == inv.UserID
	isOwner := actorID == inv.OwnerID || actorRole == models.RoleAdmin

	var allowed bool
	switch inv.Kind {
	case models.KindInvite:
		allowed = (isStudent && action != ActionCancel) || (isOwner && action == ActionCancel)
	case models.KindApplication:
		allowed = (isOwner && action != ActionCancel) || (isStudent && action == ActionCancel)
	}
	if !allowed {
		if !isStudent && !isOwner {
			return "", apperr.Forbidden("это приглашение адресовано другому пользователю")
		}
		return "", apperr.Forbidden(forbiddenActionMessage(inv.Kind, action))
	}
	return next, nil
}

func forbiddenActionMessage(kind, action string) string {
	if kind == models.KindInvite {
		if action == ActionCancel {
			return "отменить приглашение может только автор проекта"
		}
		return "ответить на приглашение может только приглашённый студент"
	}
	if action == ActionCancel {
		return "отозвать отклик может только сам студент"
	}
	return "принять или отклонить отклик может только автор проекта"
}

// CheckCanJoin проверяет, что студента можно пригласить/принять на роль.
func CheckCanJoin(project *models.Project, role *models.ProjectRole, userID, userRole string, alreadyMember bool) error {
	if project.Status != models.ProjectRecruiting {
		return apperr.Unprocessable("набор в команду закрыт: проект в статусе «" + ProjectStatusTitle(project.Status) + "»")
	}
	if role.ProjectID != project.ID {
		return apperr.NotFound("роль не найдена в этом проекте")
	}
	if userID == project.OwnerID {
		return apperr.Unprocessable("автор не может быть участником своего проекта")
	}
	if userRole != models.RoleStudent {
		return apperr.Unprocessable("в команду можно приглашать только студентов")
	}
	if alreadyMember {
		return apperr.Conflict("студент уже в команде этого проекта")
	}
	if role.Filled >= role.Slots {
		return apperr.Unprocessable("все места на роли «" + role.Title + "» уже заняты")
	}
	return nil
}
