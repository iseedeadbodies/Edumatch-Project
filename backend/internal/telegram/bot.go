package telegram

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log"
	"strings"
	"time"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/domain"
	"github.com/edumatch/backend/internal/models"
	"github.com/edumatch/backend/internal/repositories"
	"github.com/edumatch/backend/internal/services"
)

// Зависимости бота — только интерфейсы, бизнес-логика остаётся в сервисах.
type (
	API interface {
		services.MessageSender
		EditText(ctx context.Context, chatID, messageID int64, text string) error
		AnswerCallback(ctx context.Context, id, text string, alert bool) error
		GetUpdates(ctx context.Context, offset int64, timeout time.Duration) ([]Update, error)
		SetCommands(ctx context.Context, commands map[string]string, order []string) error
	}
	Linker interface {
		CompleteLink(ctx context.Context, token string, chatID int64) (string, error)
	}
	Users interface {
		GetByTelegramChat(ctx context.Context, chatID int64) (*models.User, error)
		SetNotifications(ctx context.Context, id string, enabled bool) error
	}
	Invitations interface {
		Respond(ctx context.Context, actor services.Actor, invitationID, action string) (*models.Invitation, error)
		PendingForUser(ctx context.Context, userID string) ([]models.Invitation, error)
	}
	Projects interface {
		List(ctx context.Context, actor services.Actor, f repositories.ProjectFilter) ([]models.Project, int, error)
	}
)

const (
	projectsInBotLimit = 10
	errorRetryDelay    = 5 * time.Second
)

var commandHelp = map[string]string{
	"projects": "мои проекты",
	"invites":  "приглашения без ответа",
	"on":       "включить уведомления",
	"off":      "выключить уведомления",
	"help":     "справка",
}

var commandOrder = []string{"projects", "invites", "on", "off", "help"}

type Bot struct {
	api         API
	linker      Linker
	users       Users
	invitations Invitations
	projects    Projects
	siteURL     string
	pollTimeout time.Duration
}

func NewBot(api API, linker Linker, users Users, invitations Invitations, projects Projects, siteURL string, pollTimeout time.Duration) *Bot {
	return &Bot{api: api, linker: linker, users: users, invitations: invitations, projects: projects, siteURL: siteURL, pollTimeout: pollTimeout}
}

// Run — цикл long polling до отмены контекста.
func (b *Bot) Run(ctx context.Context) {
	if err := b.api.SetCommands(ctx, commandHelp, commandOrder); err != nil {
		log.Printf("telegram: не удалось задать меню команд: %v", err)
	}
	log.Println("telegram-бот запущен")
	var offset int64
	for ctx.Err() == nil {
		updates, err := b.api.GetUpdates(ctx, offset, b.pollTimeout)
		if err != nil {
			if ctx.Err() == nil {
				log.Printf("telegram: %v", err)
				time.Sleep(errorRetryDelay)
			}
			continue
		}
		for _, u := range updates {
			offset = u.UpdateID + 1
			b.Handle(ctx, u)
		}
	}
}

// Handle обрабатывает одно обновление (сообщение или нажатие кнопки).
func (b *Bot) Handle(ctx context.Context, u Update) {
	switch {
	case u.CallbackQuery != nil:
		b.handleCallback(ctx, u.CallbackQuery)
	case u.Message != nil && strings.HasPrefix(u.Message.Text, "/"):
		b.reply(ctx, u.Message.Chat.ID, b.handleCommand(ctx, u.Message.Chat.ID, u.Message.Text))
	}
}

type reply struct {
	text    string
	buttons [][]models.Button
}

func (b *Bot) reply(ctx context.Context, chatID int64, msgs []reply) {
	for _, m := range msgs {
		if err := b.api.Send(ctx, chatID, m.text, m.buttons); err != nil {
			log.Printf("telegram: ответ в чат %d не отправлен: %v", chatID, err)
		}
	}
}

func text(s string) []reply { return []reply{{text: s}} }

// handleCommand возвращает ответы на команду.
func (b *Bot) handleCommand(ctx context.Context, chatID int64, msg string) []reply {
	fields := strings.Fields(msg)
	cmd := strings.TrimPrefix(strings.SplitN(fields[0], "@", 2)[0], "/")

	if cmd == "start" {
		if len(fields) < 2 {
			return text(b.help(false))
		}
		name, err := b.linker.CompleteLink(ctx, fields[1], chatID)
		if err != nil {
			return text("⚠️ " + userError(err))
		}
		return text(fmt.Sprintf("✅ Профиль <b>%s</b> привязан. Теперь приглашения и напоминания будут приходить сюда.\n\n%s",
			html.EscapeString(name), b.help(true)))
	}

	user, err := b.users.GetByTelegramChat(ctx, chatID)
	if err != nil {
		return text("Этот чат не привязан к профилю EduMatch. Откройте профиль на сайте и нажмите «Привязать Telegram».")
	}
	actor := services.Actor{ID: user.ID, Role: user.Role}

	switch cmd {
	case "help":
		return text(b.help(true))
	case "on", "off":
		enabled := cmd == "on"
		if err := b.users.SetNotifications(ctx, user.ID, enabled); err != nil {
			return text("⚠️ " + userError(err))
		}
		if enabled {
			return text("🔔 Уведомления включены.")
		}
		return text("🔕 Уведомления выключены. Включить снова — /on")
	case "projects":
		return text(b.projectsText(ctx, actor))
	case "invites":
		return b.invitesReplies(ctx, user.ID)
	}
	return text("Неизвестная команда. " + b.help(true))
}

func (b *Bot) help(linked bool) string {
	var sb strings.Builder
	sb.WriteString("<b>EduMatch</b> — приглашения в проекты и напоминания.\n\n")
	if !linked {
		sb.WriteString("Чтобы привязать профиль, откройте на сайте «Профиль → Привязать Telegram».\n\n")
	}
	for _, c := range commandOrder {
		sb.WriteString(fmt.Sprintf("/%s — %s\n", c, commandHelp[c]))
	}
	return sb.String()
}

func (b *Bot) projectsText(ctx context.Context, actor services.Actor) string {
	list, total, err := b.projects.List(ctx, actor, repositories.ProjectFilter{MemberID: actor.ID, Limit: projectsInBotLimit})
	if err != nil {
		return "⚠️ " + userError(err)
	}
	if total == 0 {
		return "У вас пока нет проектов."
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("<b>Ваши проекты</b> (%d):\n", total))
	for _, p := range list {
		role := "участник"
		if p.OwnerID == actor.ID {
			role = "автор"
		}
		deadline := "без дедлайна"
		if p.Deadline != nil {
			deadline = "до " + p.Deadline.Format("02.01.2006")
		}
		sb.WriteString(fmt.Sprintf("\n• <b>%s</b> — %s, %s (%s)", html.EscapeString(p.Title), domain.ProjectStatusTitle(p.Status), deadline, role))
		if b.siteURL != "" {
			sb.WriteString(fmt.Sprintf("\n  %s/projects/%s", b.siteURL, p.ID))
		}
	}
	return sb.String()
}

func (b *Bot) invitesReplies(ctx context.Context, userID string) []reply {
	list, err := b.invitations.PendingForUser(ctx, userID)
	if err != nil {
		return text("⚠️ " + userError(err))
	}
	if len(list) == 0 {
		return text("Приглашений без ответа нет.")
	}
	out := []reply{{text: fmt.Sprintf("Приглашений без ответа: %d", len(list))}}
	for i := range list {
		out = append(out, reply{text: services.InvitationText(&list[i]), buttons: services.InviteButtons(list[i].ID)})
	}
	return out
}

// handleCallback — нажатие «Принять / Отказаться»: меняет статус приглашения на сайте.
func (b *Bot) handleCallback(ctx context.Context, q *CallbackQuery) {
	answer := func(msg string, alert bool) {
		if err := b.api.AnswerCallback(ctx, q.ID, msg, alert); err != nil {
			log.Printf("telegram: answerCallbackQuery: %v", err)
		}
	}
	action, invID, err := domain.ParseInvitationCallback(q.Data)
	if err != nil {
		answer(userError(err), true)
		return
	}
	user, err := b.users.GetByTelegramChat(ctx, q.From.ID)
	if err != nil {
		answer("Чат не привязан к профилю EduMatch", true)
		return
	}
	inv, err := b.invitations.Respond(ctx, services.Actor{ID: user.ID, Role: user.Role}, invID, action)
	if err != nil {
		answer(userError(err), true)
		return
	}
	result := "✅ Вы приняли приглашение"
	if inv.Status == models.InvitationDeclined {
		result = "❌ Вы отказались от приглашения"
	}
	answer(result, false)
	if q.Message != nil {
		final := fmt.Sprintf("%s в проект <b>%s</b> (роль «%s»).", result, html.EscapeString(inv.ProjectTitle), html.EscapeString(inv.RoleTitle))
		if err := b.api.EditText(ctx, q.Message.Chat.ID, q.Message.MessageID, final); err != nil {
			log.Printf("telegram: editMessageText: %v", err)
		}
	}
}

func userError(err error) string {
	if e, ok := apperr.As(err); ok {
		return e.Message
	}
	if errors.Is(err, context.Canceled) {
		return "операция отменена"
	}
	log.Printf("telegram: внутренняя ошибка: %v", err)
	return "внутренняя ошибка, попробуйте позже"
}
