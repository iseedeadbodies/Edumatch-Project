package telegram

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/models"
	"github.com/edumatch/backend/internal/repositories"
	"github.com/edumatch/backend/internal/services"
)

type fakeAPI struct {
	sent     []string
	answers  []string
	edited   []string
	keyboard [][]models.Button
}

func (f *fakeAPI) Send(_ context.Context, _ int64, text string, b [][]models.Button) error {
	f.sent = append(f.sent, text)
	f.keyboard = b
	return nil
}
func (f *fakeAPI) EditText(_ context.Context, _, _ int64, text string) error {
	f.edited = append(f.edited, text)
	return nil
}
func (f *fakeAPI) AnswerCallback(_ context.Context, _ string, text string, _ bool) error {
	f.answers = append(f.answers, text)
	return nil
}
func (f *fakeAPI) GetUpdates(context.Context, int64, time.Duration) ([]Update, error) {
	return nil, nil
}
func (f *fakeAPI) SetCommands(context.Context, map[string]string, []string) error { return nil }

type fakeLinker struct{ chat int64 }

func (f *fakeLinker) CompleteLink(_ context.Context, token string, chatID int64) (string, error) {
	if token != "good" {
		return "", apperr.Unprocessable("срок действия ссылки истёк")
	}
	f.chat = chatID
	return "Аида", nil
}

type fakeUsers struct{ enabled bool }

func (f *fakeUsers) GetByTelegramChat(_ context.Context, chatID int64) (*models.User, error) {
	if chatID != 7 {
		return nil, repositories.ErrNotFound
	}
	return &models.User{ID: "aida", Role: models.RoleStudent}, nil
}
func (f *fakeUsers) SetNotifications(_ context.Context, _ string, enabled bool) error {
	f.enabled = enabled
	return nil
}

type fakeInvitations struct{ status map[string]string }

func (f *fakeInvitations) Respond(_ context.Context, actor services.Actor, id, action string) (*models.Invitation, error) {
	if f.status[id] != models.InvitationPending {
		return nil, apperr.Unprocessable("на это уже ответили")
	}
	f.status[id] = map[string]string{"accept": models.InvitationAccepted, "decline": models.InvitationDeclined}[action]
	return &models.Invitation{ID: id, Status: f.status[id], ProjectTitle: "EduMatch", RoleTitle: "Frontend", UserID: actor.ID}, nil
}
func (f *fakeInvitations) PendingForUser(context.Context, string) ([]models.Invitation, error) {
	return []models.Invitation{{ID: "inv1", ProjectTitle: "EduMatch", RoleTitle: "Frontend"}}, nil
}

type fakeProjects struct{}

func (fakeProjects) List(context.Context, services.Actor, repositories.ProjectFilter) ([]models.Project, int, error) {
	return []models.Project{{ID: "p1", Title: "EduMatch", Status: models.ProjectInProgress, OwnerID: "x"}}, 1, nil
}

func newTestBot() (*Bot, *fakeAPI, *fakeUsers, *fakeInvitations, *fakeLinker) {
	api, users, invs, linker := &fakeAPI{}, &fakeUsers{}, &fakeInvitations{status: map[string]string{"inv1": "pending"}}, &fakeLinker{}
	return NewBot(api, linker, users, invs, fakeProjects{}, "https://edumatch.example", time.Second), api, users, invs, linker
}

func msg(chat int64, text string) Update {
	return Update{Message: &Message{Chat: Chat{ID: chat}, Text: text}}
}

func TestBot_StartWithTokenLinksProfile(t *testing.T) {
	bot, api, _, _, linker := newTestBot()
	bot.Handle(context.Background(), msg(7, "/start good"))
	if linker.chat != 7 || !strings.Contains(api.sent[0], "привязан") {
		t.Fatalf("ожидали привязку чата 7, ответ: %v", api.sent)
	}
	bot.Handle(context.Background(), msg(8, "/start expired"))
	if !strings.Contains(api.sent[1], "истёк") {
		t.Fatalf("ожидали сообщение об истёкшей ссылке: %v", api.sent[1])
	}
}

func TestBot_AcceptButtonChangesInvitationStatus(t *testing.T) {
	bot, api, _, invs, _ := newTestBot()
	press := Update{CallbackQuery: &CallbackQuery{ID: "q", From: User{ID: 7}, Data: "inv:accept:inv1",
		Message: &Message{MessageID: 1, Chat: Chat{ID: 7}}}}
	bot.Handle(context.Background(), press)
	if invs.status["inv1"] != models.InvitationAccepted {
		t.Fatalf("статус приглашения не изменился: %v", invs.status)
	}
	if len(api.edited) != 1 || !strings.Contains(api.edited[0], "приняли") {
		t.Fatalf("сообщение с кнопками должно замениться результатом: %v", api.edited)
	}
	bot.Handle(context.Background(), press) // повторное нажатие
	if !strings.Contains(api.answers[1], "уже ответили") {
		t.Fatalf("повторное нажатие должно давать понятную ошибку: %v", api.answers)
	}
}

func TestBot_CommandsOnOffInvitesProjects(t *testing.T) {
	bot, api, users, _, _ := newTestBot()
	ctx := context.Background()
	bot.Handle(ctx, msg(7, "/off"))
	if users.enabled {
		t.Fatal("/off должен выключать уведомления")
	}
	bot.Handle(ctx, msg(7, "/on"))
	if !users.enabled {
		t.Fatal("/on должен включать уведомления")
	}
	bot.Handle(ctx, msg(7, "/invites"))
	if len(api.keyboard) != 1 || len(api.keyboard[0]) != 2 {
		t.Fatalf("приглашение должно приходить с кнопками Принять/Отказаться: %v", api.keyboard)
	}
	bot.Handle(ctx, msg(7, "/projects"))
	if last := api.sent[len(api.sent)-1]; !strings.Contains(last, "EduMatch") || !strings.Contains(last, "в работе") {
		t.Fatalf("/projects должен перечислять проекты: %s", last)
	}
	bot.Handle(ctx, msg(99, "/projects"))
	if last := api.sent[len(api.sent)-1]; !strings.Contains(last, "не привязан") {
		t.Fatalf("непривязанный чат должен получать подсказку: %s", last)
	}
}
