package services

import (
	"context"
	"log"
	"time"

	"github.com/edumatch/backend/internal/config"
	"github.com/edumatch/backend/internal/domain"
	"github.com/edumatch/backend/internal/models"
)

// MessageSender — канал доставки (Telegram). Интерфейс позволяет подменить его в тестах.
type MessageSender interface {
	Send(ctx context.Context, chatID int64, text string, buttons [][]models.Button) error
}

const dispatchBatch = 50

// Причины, по которым уведомление пропущено.
const (
	SkipNoTelegram = "Telegram не привязан к профилю"
	SkipDisabled   = "уведомления выключены командой /off"
	SkipBotOff     = "Telegram-бот не настроен на сервере"
)

// Dispatcher периодически отправляет уведомления из журнала и повторяет неудачные попытки.
type Dispatcher struct {
	store  NotificationStore
	sender MessageSender // nil — бот не настроен
	cfg    config.NotifyConfig
	now    func() time.Time
}

func NewDispatcher(store NotificationStore, sender MessageSender, cfg config.NotifyConfig) *Dispatcher {
	return &Dispatcher{store: store, sender: sender, cfg: cfg, now: time.Now}
}

func (d *Dispatcher) Run(ctx context.Context) {
	ticker := time.NewTicker(d.cfg.DispatchInterval)
	defer ticker.Stop()
	for {
		d.DispatchOnce(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// DispatchOnce обрабатывает одну пачку уведомлений, которые пора отправить.
func (d *Dispatcher) DispatchOnce(ctx context.Context) {
	due, err := d.store.Due(ctx, d.now(), dispatchBatch)
	if err != nil {
		log.Printf("dispatcher: %v", err)
		return
	}
	for i := range due {
		d.deliver(ctx, &due[i])
	}
}

func (d *Dispatcher) deliver(ctx context.Context, n *models.Notification) {
	var skip string
	switch {
	case d.sender == nil:
		skip = SkipBotOff
	case n.ChatID == nil:
		skip = SkipNoTelegram
	case !n.NotificationsEnabled:
		skip = SkipDisabled
	}
	if skip != "" {
		if err := d.store.MarkSkipped(ctx, n.ID, skip); err != nil {
			log.Printf("dispatcher: %v", err)
		}
		return
	}
	attempts := n.Attempts + 1
	sendErr := d.sender.Send(ctx, *n.ChatID, n.Text, n.Buttons)
	if sendErr == nil {
		if err := d.store.MarkSent(ctx, n.ID, attempts); err != nil {
			log.Printf("dispatcher: %v", err)
		}
		return
	}
	var next *time.Time
	if delay, ok := domain.RetryDelay(attempts, d.cfg.MaxAttempts, d.cfg.RetryBaseDelay); ok {
		t := d.now().Add(delay)
		next = &t
	}
	log.Printf("уведомление %d: попытка %d не удалась: %v", n.ID, attempts, sendErr)
	if err := d.store.MarkAttemptFailed(ctx, n.ID, attempts, sendErr.Error(), next); err != nil {
		log.Printf("dispatcher: %v", err)
	}
}
