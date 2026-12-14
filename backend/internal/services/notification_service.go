package services

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log"
	"time"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/domain"
	"github.com/edumatch/backend/internal/models"
	"github.com/edumatch/backend/internal/repositories"
)

type NotificationStore interface {
	Create(ctx context.Context, n *models.Notification) (bool, error)
	GetByID(ctx context.Context, id int64) (*models.Notification, error)
	Due(ctx context.Context, now time.Time, limit int) ([]models.Notification, error)
	ByUser(ctx context.Context, userID string, limit int) ([]models.Notification, error)
	All(ctx context.Context, status string, limit int) ([]models.Notification, error)
	MarkSent(ctx context.Context, id int64, attempts int) error
	MarkSkipped(ctx context.Context, id int64, reason string) error
	MarkAttemptFailed(ctx context.Context, id int64, attempts int, errText string, next *time.Time) error
	Retry(ctx context.Context, id int64) error
}

// Виды уведомлений.
const (
	KindInvitation         = "invitation"
	KindApplication        = "application"
	KindInvitationAnswer   = "invitation_answer"
	KindProjectStatus      = "project_status"
	KindDeadlineReminder   = "deadline_reminder"
	KindInvitationReminder = "invitation_reminder"
)

const notificationListLimit = 100

// NotificationService записывает уведомления в журнал. Доставкой занимается Dispatcher.
// Реализует InvitationNotifier и ProjectEvents, поэтому подписывается на события сервисов.
type NotificationService struct {
	store NotificationStore
	team  TeamReader
}

func NewNotificationService(store NotificationStore, team TeamReader) *NotificationService {
	return &NotificationService{store: store, team: team}
}

func (s *NotificationService) enqueue(ctx context.Context, userID, kind, text string, buttons [][]models.Button, dedupe string) {
	n := &models.Notification{UserID: userID, Kind: kind, Text: text, Buttons: buttons}
	if dedupe != "" {
		n.DedupeKey = &dedupe
	}
	if _, err := s.store.Create(ctx, n); err != nil {
		log.Printf("уведомление %s для %s не записано: %v", kind, userID, err)
	}
}

func esc(s string) string { return html.EscapeString(s) }

// InviteButtons — кнопки «Принять / Отказаться» для приглашения.
func InviteButtons(invitationID string) [][]models.Button {
	return [][]models.Button{{
		{Text: "✅ Принять", Data: domain.InvitationCallback(domain.ActionAccept, invitationID)},
		{Text: "❌ Отказаться", Data: domain.InvitationCallback(domain.ActionDecline, invitationID)},
	}}
}

func InvitationText(inv *models.Invitation) string {
	text := fmt.Sprintf("📩 Вас пригласили в проект <b>%s</b> на роль <b>%s</b>.", esc(inv.ProjectTitle), esc(inv.RoleTitle))
	if inv.Message != "" {
		text += "\n\nСообщение автора: «" + esc(inv.Message) + "»"
	}
	return text
}

func (s *NotificationService) InvitationCreated(ctx context.Context, inv *models.Invitation) {
	if inv.Kind == models.KindInvite {
		s.enqueue(ctx, inv.UserID, KindInvitation, InvitationText(inv), InviteButtons(inv.ID), "")
		return
	}
	text := fmt.Sprintf("🙋 %s откликнулся(-ась) на роль <b>%s</b> в проекте <b>%s</b>. Ответьте на сайте.",
		esc(inv.UserName), esc(inv.RoleTitle), esc(inv.ProjectTitle))
	s.enqueue(ctx, inv.OwnerID, KindApplication, text, nil, "")
}

func (s *NotificationService) InvitationAnswered(ctx context.Context, inv *models.Invitation) {
	verb := map[string]string{
		models.InvitationAccepted: "✅ принял(а)", models.InvitationDeclined: "❌ отклонил(а)", models.InvitationCancelled: "↩️ отменил(а)",
	}[inv.Status]
	switch {
	case inv.Kind == models.KindInvite && inv.Status != models.InvitationCancelled:
		// студент ответил — сообщаем автору
		s.enqueue(ctx, inv.OwnerID, KindInvitationAnswer, fmt.Sprintf("%s %s приглашение в проект <b>%s</b> (роль «%s»).",
			esc(inv.UserName), verb, esc(inv.ProjectTitle), esc(inv.RoleTitle)), nil, "")
	case inv.Kind == models.KindInvite:
		s.enqueue(ctx, inv.UserID, KindInvitationAnswer, fmt.Sprintf("Автор отменил приглашение в проект <b>%s</b>.",
			esc(inv.ProjectTitle)), nil, "")
	case inv.Status == models.InvitationCancelled:
		s.enqueue(ctx, inv.OwnerID, KindInvitationAnswer, fmt.Sprintf("%s отозвал(а) отклик на роль «%s» в проекте <b>%s</b>.",
			esc(inv.UserName), esc(inv.RoleTitle), esc(inv.ProjectTitle)), nil, "")
	default:
		// автор ответил на отклик — сообщаем студенту
		s.enqueue(ctx, inv.UserID, KindInvitationAnswer, fmt.Sprintf("Автор проекта <b>%s</b> %s ваш отклик на роль «%s».",
			esc(inv.ProjectTitle), verb, esc(inv.RoleTitle)), nil, "")
	}
}

func (s *NotificationService) ProjectStatusChanged(ctx context.Context, p *models.Project, from string) {
	var text string
	switch p.Status {
	case models.ProjectInProgress:
		text = fmt.Sprintf("🚀 Состав команды проекта <b>%s</b> утверждён, работа началась!", esc(p.Title))
	case models.ProjectCompleted:
		text = fmt.Sprintf("🏁 Проект <b>%s</b> завершён. Оцените навыки участников команды (peer review) на сайте.", esc(p.Title))
	case models.ProjectCancelled:
		text = fmt.Sprintf("Проект <b>%s</b> отменён автором.", esc(p.Title))
	default:
		return
	}
	for _, m := range p.Team {
		s.enqueue(ctx, m.UserID, KindProjectStatus, text, nil, "")
	}
}

func (s *NotificationService) ForUser(ctx context.Context, userID string) ([]models.Notification, error) {
	return s.store.ByUser(ctx, userID, notificationListLimit)
}

func (s *NotificationService) All(ctx context.Context, status string) ([]models.Notification, error) {
	return s.store.All(ctx, status, notificationListLimit)
}

// Retry — ручной повтор неотправленного уведомления (своего или любого для администратора).
func (s *NotificationService) Retry(ctx context.Context, actor Actor, id int64) error {
	n, err := s.store.GetByID(ctx, id)
	if err != nil {
		return mapNotFound(err, "уведомление не найдено")
	}
	if n.UserID != actor.ID && actor.Role != models.RoleAdmin {
		return apperr.Forbidden("это не ваше уведомление")
	}
	if err := s.store.Retry(ctx, id); err != nil {
		if errors.Is(err, repositories.ErrStatusChanged) {
			return apperr.Unprocessable("повторить можно только уведомление со статусом «ошибка» или «пропущено»")
		}
		return err
	}
	return nil
}
