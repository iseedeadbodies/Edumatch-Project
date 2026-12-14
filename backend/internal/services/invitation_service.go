package services

import (
	"context"
	"errors"
	"log"
	"strings"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/domain"
	"github.com/edumatch/backend/internal/models"
	"github.com/edumatch/backend/internal/repositories"
)

type InvitationStore interface {
	Create(ctx context.Context, inv *models.Invitation) error
	GetByID(ctx context.Context, id string) (*models.Invitation, error)
	ByProject(ctx context.Context, projectID string) ([]models.Invitation, error)
	ByUser(ctx context.Context, userID string) ([]models.Invitation, error)
	PendingByUser(ctx context.Context, userID string) ([]models.Invitation, error)
	SetStatus(ctx context.Context, id, from, to string) error
	Accept(ctx context.Context, inv *models.Invitation) error
	CancelPending(ctx context.Context, projectID string) (int64, error)
}

type TeamStore interface {
	TeamReader
	IsMember(ctx context.Context, projectID, userID string) (bool, error)
	RemoveMember(ctx context.Context, projectID, userID string) error
}

// InvitationNotifier — внешние уведомления о приглашениях (Telegram). По умолчанию ничего не делает.
type InvitationNotifier interface {
	InvitationCreated(ctx context.Context, inv *models.Invitation)
	InvitationAnswered(ctx context.Context, inv *models.Invitation)
}

type noNotifier struct{}

func (noNotifier) InvitationCreated(context.Context, *models.Invitation)  {}
func (noNotifier) InvitationAnswered(context.Context, *models.Invitation) {}

type InvitationService struct {
	invitations InvitationStore
	projects    ProjectStore
	team        TeamStore
	users       UserStore
	notifier    InvitationNotifier
}

func NewInvitationService(invitations InvitationStore, projects ProjectStore, team TeamStore, users UserStore) *InvitationService {
	return &InvitationService{invitations: invitations, projects: projects, team: team, users: users, notifier: noNotifier{}}
}

func (s *InvitationService) SetNotifier(n InvitationNotifier) { s.notifier = n }

// checkJoin загружает проект, роль и студента и проверяет, что студента можно взять на роль.
func (s *InvitationService) checkJoin(ctx context.Context, projectID, roleID, userID string) (*models.Project, error) {
	p, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return nil, mapNotFound(err, "проект не найден")
	}
	role, err := s.projects.GetRole(ctx, roleID)
	if err != nil {
		return nil, mapNotFound(err, "роль не найдена")
	}
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, mapNotFound(err, "студент не найден")
	}
	member, err := s.team.IsMember(ctx, projectID, userID)
	if err != nil {
		return nil, err
	}
	return p, domain.CheckCanJoin(p, role, userID, user.Role, member)
}

func (s *InvitationService) create(ctx context.Context, inv *models.Invitation) (*models.Invitation, error) {
	if err := s.invitations.Create(ctx, inv); err != nil {
		if repositories.IsUniqueViolation(err) {
			return nil, apperr.Conflict("у студента уже есть активное приглашение или отклик в этот проект")
		}
		return nil, err
	}
	full, err := s.invitations.GetByID(ctx, inv.ID)
	if err != nil {
		return nil, err
	}
	s.notifier.InvitationCreated(ctx, full)
	return full, nil
}

// Invite — автор приглашает студента на роль.
func (s *InvitationService) Invite(ctx context.Context, actor Actor, projectID, roleID, userID, message string) (*models.Invitation, error) {
	p, err := s.checkJoin(ctx, projectID, roleID, userID)
	if err != nil {
		return nil, err
	}
	if !domain.CanEditProject(p, actor.ID, actor.Role) {
		return nil, apperr.Forbidden("приглашать в команду может только автор проекта")
	}
	return s.create(ctx, &models.Invitation{ProjectID: projectID, RoleID: roleID, UserID: userID,
		Kind: models.KindInvite, Message: strings.TrimSpace(message)})
}

// Apply — студент откликается на роль.
func (s *InvitationService) Apply(ctx context.Context, actor Actor, projectID, roleID, message string) (*models.Invitation, error) {
	if _, err := s.checkJoin(ctx, projectID, roleID, actor.ID); err != nil {
		return nil, err
	}
	return s.create(ctx, &models.Invitation{ProjectID: projectID, RoleID: roleID, UserID: actor.ID,
		Kind: models.KindApplication, Message: strings.TrimSpace(message)})
}

// Respond — принять, отклонить или отменить приглашение/отклик (через машину состояний).
func (s *InvitationService) Respond(ctx context.Context, actor Actor, invitationID, action string) (*models.Invitation, error) {
	inv, err := s.invitations.GetByID(ctx, invitationID)
	if err != nil {
		return nil, mapNotFound(err, "приглашение не найдено")
	}
	next, err := domain.ResolveInvitation(inv, actor.ID, actor.Role, action)
	if err != nil {
		return nil, err
	}
	if next == models.InvitationAccepted {
		if _, err := s.checkJoin(ctx, inv.ProjectID, inv.RoleID, inv.UserID); err != nil {
			return nil, err
		}
		err = s.invitations.Accept(ctx, inv)
	} else {
		err = s.invitations.SetStatus(ctx, inv.ID, models.InvitationPending, next)
	}
	switch {
	case errors.Is(err, repositories.ErrRoleFull):
		return nil, apperr.Unprocessable("пока вы отвечали, все места на роли «" + inv.RoleTitle + "» заняли")
	case errors.Is(err, repositories.ErrAlreadyMember):
		return nil, apperr.Conflict("студент уже в команде этого проекта")
	case errors.Is(err, repositories.ErrStatusChanged):
		return nil, apperr.Conflict("на приглашение уже ответили")
	case err != nil:
		return nil, err
	}
	updated, err := s.invitations.GetByID(ctx, inv.ID)
	if err != nil {
		return nil, err
	}
	s.notifier.InvitationAnswered(ctx, updated)
	return updated, nil
}

func (s *InvitationService) ForProject(ctx context.Context, actor Actor, projectID string) ([]models.Invitation, error) {
	p, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return nil, mapNotFound(err, "проект не найден")
	}
	if !domain.CanEditProject(p, actor.ID, actor.Role) {
		return nil, apperr.Forbidden("список приглашений видит только автор проекта")
	}
	return s.invitations.ByProject(ctx, projectID)
}

func (s *InvitationService) ForUser(ctx context.Context, userID string) ([]models.Invitation, error) {
	return s.invitations.ByUser(ctx, userID)
}

func (s *InvitationService) PendingForUser(ctx context.Context, userID string) ([]models.Invitation, error) {
	return s.invitations.PendingByUser(ctx, userID)
}

// RemoveMember — автор исключает участника, пока идёт набор.
func (s *InvitationService) RemoveMember(ctx context.Context, actor Actor, projectID, userID string) error {
	p, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return mapNotFound(err, "проект не найден")
	}
	if !domain.CanEditProject(p, actor.ID, actor.Role) {
		return apperr.Forbidden("исключать участников может только автор проекта")
	}
	if !domain.IsRecruiting(p) {
		return apperr.Unprocessable("состав команды утверждён — исключать участников больше нельзя")
	}
	return mapNotFound(s.team.RemoveMember(ctx, projectID, userID), "участник не найден в команде")
}

// ProjectStatusChanged — когда набор закрыт, ожидающие приглашения автоматически отменяются.
func (s *InvitationService) ProjectStatusChanged(ctx context.Context, p *models.Project, from string) {
	if from != models.ProjectRecruiting {
		return
	}
	if n, err := s.invitations.CancelPending(ctx, p.ID); err != nil {
		log.Printf("не удалось отменить приглашения проекта %s: %v", p.ID, err)
	} else if n > 0 {
		log.Printf("проект %s: набор закрыт, отменено приглашений: %d", p.ID, n)
	}
}
