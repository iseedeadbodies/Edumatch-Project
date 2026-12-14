package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/edumatch/backend/internal/config"
	"github.com/edumatch/backend/internal/models"
)

type DeadlineSource interface {
	WithDeadlineBetween(ctx context.Context, from, to time.Time) ([]models.Project, error)
}

type StaleInvitations interface {
	PendingOlderThan(ctx context.Context, before time.Time) ([]models.Invitation, error)
}

// ReminderService по расписанию напоминает о близком дедлайне и о приглашениях без ответа.
// Повторы исключаются ключом dedupe_key в журнале уведомлений.
type ReminderService struct {
	notifications *NotificationService
	projects      DeadlineSource
	team          TeamReader
	invitations   StaleInvitations
	cfg           config.NotifyConfig
	now           func() time.Time
}

func NewReminderService(n *NotificationService, projects DeadlineSource, team TeamReader, inv StaleInvitations, cfg config.NotifyConfig) *ReminderService {
	return &ReminderService{notifications: n, projects: projects, team: team, invitations: inv, cfg: cfg, now: time.Now}
}

func (s *ReminderService) Run(ctx context.Context) {
	ticker := time.NewTicker(s.cfg.ReminderInterval)
	defer ticker.Stop()
	for {
		s.RunOnce(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *ReminderService) RunOnce(ctx context.Context) {
	now := s.now()
	projects, err := s.projects.WithDeadlineBetween(ctx, now, now.Add(s.cfg.DeadlineRemindBefore))
	if err != nil {
		log.Printf("напоминания о дедлайнах: %v", err)
	}
	for _, p := range projects {
		team, err := s.team.Team(ctx, p.ID)
		if err != nil {
			log.Printf("напоминания о дедлайнах: %v", err)
			continue
		}
		deadline := p.Deadline.Format("02.01.2006")
		text := fmt.Sprintf("⏰ Дедлайн проекта <b>%s</b> — %s.", esc(p.Title), deadline)
		recipients := []string{p.OwnerID}
		for _, m := range team {
			recipients = append(recipients, m.UserID)
		}
		for _, uid := range recipients {
			s.notifications.enqueue(ctx, uid, KindDeadlineReminder, text, nil,
				fmt.Sprintf("deadline:%s:%s:%s", p.ID, uid, p.Deadline.Format("2006-01-02")))
		}
	}

	stale, err := s.invitations.PendingOlderThan(ctx, now.Add(-s.cfg.InviteRemindAfter))
	if err != nil {
		log.Printf("напоминания о приглашениях: %v", err)
	}
	for i := range stale {
		inv := &stale[i]
		s.notifications.enqueue(ctx, inv.UserID, KindInvitationReminder, "🔔 Напоминание: приглашение ждёт ответа.\n\n"+InvitationText(inv),
			InviteButtons(inv.ID), "invite-reminder:"+inv.ID)
	}
}
