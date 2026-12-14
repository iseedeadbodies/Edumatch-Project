package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/edumatch/backend/internal/config"
	"github.com/edumatch/backend/internal/models"
)

// fakeStore — журнал уведомлений в памяти.
type fakeStore struct {
	NotificationStore
	items map[int64]*models.Notification
}

func (f *fakeStore) Due(_ context.Context, now time.Time, _ int) ([]models.Notification, error) {
	var out []models.Notification
	for _, n := range f.items {
		if n.Status == models.NotificationPending && !n.NextAttemptAt.After(now) {
			out = append(out, *n)
		}
	}
	return out, nil
}

func (f *fakeStore) MarkSent(_ context.Context, id int64, attempts int) error {
	f.items[id].Status, f.items[id].Attempts = models.NotificationSent, attempts
	return nil
}

func (f *fakeStore) MarkSkipped(_ context.Context, id int64, reason string) error {
	f.items[id].Status, f.items[id].LastError = models.NotificationSkipped, reason
	return nil
}

func (f *fakeStore) MarkAttemptFailed(_ context.Context, id int64, attempts int, errText string, next *time.Time) error {
	n := f.items[id]
	n.Attempts, n.LastError = attempts, errText
	if next == nil {
		n.Status = models.NotificationFailed
	} else {
		n.NextAttemptAt = *next
	}
	return nil
}

type fakeSender struct {
	failures int // сколько первых отправок завершится ошибкой
	sent     int
}

func (s *fakeSender) Send(context.Context, int64, string, [][]models.Button) error {
	if s.failures > 0 {
		s.failures--
		return errors.New("telegram недоступен")
	}
	s.sent++
	return nil
}

func newDispatcher(store *fakeStore, sender MessageSender, now *time.Time) *Dispatcher {
	d := NewDispatcher(store, sender, config.NotifyConfig{MaxAttempts: 3, RetryBaseDelay: time.Minute})
	d.now = func() time.Time { return *now }
	return d
}

func chat(id int64) *int64 { return &id }

func TestDispatcher_RetriesThenSends(t *testing.T) {
	now := time.Now()
	store := &fakeStore{items: map[int64]*models.Notification{1: {ID: 1, Status: "pending", ChatID: chat(42), NotificationsEnabled: true, NextAttemptAt: now}}}
	sender := &fakeSender{failures: 1}
	d := newDispatcher(store, sender, &now)

	d.DispatchOnce(context.Background())
	n := store.items[1]
	if n.Status != models.NotificationPending || n.Attempts != 1 || !n.NextAttemptAt.Equal(now.Add(time.Minute)) {
		t.Fatalf("после ошибки ожидали повтор через минуту: %+v", n)
	}
	d.DispatchOnce(context.Background()) // ещё рано — ничего не происходит
	if sender.sent != 0 {
		t.Fatal("повтор не должен отправляться раньше времени")
	}
	now = now.Add(time.Minute)
	d.DispatchOnce(context.Background())
	if n.Status != models.NotificationSent || n.Attempts != 2 {
		t.Fatalf("ожидали доставку со второй попытки: %+v", n)
	}
}

func TestDispatcher_FailsAfterMaxAttempts(t *testing.T) {
	now := time.Now()
	store := &fakeStore{items: map[int64]*models.Notification{1: {ID: 1, Status: "pending", ChatID: chat(1), NotificationsEnabled: true, NextAttemptAt: now}}}
	d := newDispatcher(store, &fakeSender{failures: 10}, &now)
	for i := 0; i < 3; i++ {
		d.DispatchOnce(context.Background())
		now = now.Add(time.Hour)
	}
	if n := store.items[1]; n.Status != models.NotificationFailed || n.Attempts != 3 || n.LastError == "" {
		t.Fatalf("после 3 попыток ожидали статус failed с ошибкой: %+v", n)
	}
}

func TestDispatcher_SkipsWithoutTelegramOrWhenDisabled(t *testing.T) {
	now := time.Now()
	store := &fakeStore{items: map[int64]*models.Notification{
		1: {ID: 1, Status: "pending", ChatID: nil, NotificationsEnabled: true, NextAttemptAt: now},
		2: {ID: 2, Status: "pending", ChatID: chat(5), NotificationsEnabled: false, NextAttemptAt: now},
	}}
	sender := &fakeSender{}
	newDispatcher(store, sender, &now).DispatchOnce(context.Background())
	if store.items[1].LastError != SkipNoTelegram || store.items[2].LastError != SkipDisabled || sender.sent != 0 {
		t.Fatalf("ожидали пропуск обоих уведомлений: %+v %+v", store.items[1], store.items[2])
	}
}
