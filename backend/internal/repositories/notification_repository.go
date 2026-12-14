package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/edumatch/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type NotificationRepository struct {
	db *pgxpool.Pool
}

func NewNotificationRepository(db *pgxpool.Pool) *NotificationRepository {
	return &NotificationRepository{db: db}
}

const notificationColumns = `n.id, n.user_id, u.full_name, n.kind, n.text, n.buttons, n.status, n.attempts,
	n.last_error, n.next_attempt_at, n.created_at, n.sent_at, u.telegram_chat_id, u.notifications_enabled`

func scanNotification(row pgx.Row) (*models.Notification, error) {
	var n models.Notification
	err := row.Scan(&n.ID, &n.UserID, &n.UserName, &n.Kind, &n.Text, &n.Buttons, &n.Status, &n.Attempts,
		&n.LastError, &n.NextAttemptAt, &n.CreatedAt, &n.SentAt, &n.ChatID, &n.NotificationsEnabled)
	if err != nil {
		return nil, notFound(err)
	}
	if n.Buttons == nil {
		n.Buttons = [][]models.Button{}
	}
	return &n, nil
}

// Create добавляет уведомление в журнал. Если dedupe_key уже встречался — ничего не делает и возвращает false.
func (r *NotificationRepository) Create(ctx context.Context, n *models.Notification) (bool, error) {
	if n.Buttons == nil {
		n.Buttons = [][]models.Button{}
	}
	err := r.db.QueryRow(ctx, `INSERT INTO notifications (user_id, kind, text, buttons, dedupe_key)
		VALUES ($1, $2, $3, $4, $5) ON CONFLICT (dedupe_key) DO NOTHING RETURNING id, created_at`,
		n.UserID, n.Kind, n.Text, n.Buttons, n.DedupeKey).Scan(&n.ID, &n.CreatedAt)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (r *NotificationRepository) GetByID(ctx context.Context, id int64) (*models.Notification, error) {
	return scanNotification(r.db.QueryRow(ctx, `SELECT `+notificationColumns+`
		FROM notifications n JOIN users u ON u.id = n.user_id WHERE n.id = $1`, id))
}

// Due — уведомления, которые пора отправить.
func (r *NotificationRepository) Due(ctx context.Context, now time.Time, limit int) ([]models.Notification, error) {
	return r.list(ctx, `WHERE n.status = 'pending' AND n.next_attempt_at <= $1 ORDER BY n.next_attempt_at LIMIT $2`, now, limit)
}

func (r *NotificationRepository) ByUser(ctx context.Context, userID string, limit int) ([]models.Notification, error) {
	return r.list(ctx, `WHERE n.user_id = $1 ORDER BY n.created_at DESC LIMIT $2`, userID, limit)
}

func (r *NotificationRepository) All(ctx context.Context, status string, limit int) ([]models.Notification, error) {
	return r.list(ctx, `WHERE ($1 = '' OR n.status = $1) ORDER BY n.created_at DESC LIMIT $2`, status, limit)
}

func (r *NotificationRepository) list(ctx context.Context, tail string, args ...any) ([]models.Notification, error) {
	rows, err := r.db.Query(ctx, `SELECT `+notificationColumns+` FROM notifications n JOIN users u ON u.id = n.user_id `+tail, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Notification
	for rows.Next() {
		n, err := scanNotification(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *n)
	}
	return orEmpty(out), rows.Err()
}

func (r *NotificationRepository) MarkSent(ctx context.Context, id int64, attempts int) error {
	_, err := r.db.Exec(ctx, `UPDATE notifications SET status='sent', attempts=$2, sent_at=now(), last_error='' WHERE id=$1`, id, attempts)
	return err
}

func (r *NotificationRepository) MarkSkipped(ctx context.Context, id int64, reason string) error {
	_, err := r.db.Exec(ctx, `UPDATE notifications SET status='skipped', last_error=$2 WHERE id=$1`, id, reason)
	return err
}

// MarkAttemptFailed записывает неудачную попытку: либо назначает повтор, либо переводит в failed.
func (r *NotificationRepository) MarkAttemptFailed(ctx context.Context, id int64, attempts int, errText string, next *time.Time) error {
	status := "pending"
	if next == nil {
		status = "failed"
	}
	_, err := r.db.Exec(ctx, `UPDATE notifications SET status=$2, attempts=$3, last_error=$4,
		next_attempt_at=COALESCE($5, next_attempt_at) WHERE id=$1`, id, status, attempts, errText, next)
	return err
}

// Retry ставит уведомление в очередь заново (ручной повтор из журнала).
func (r *NotificationRepository) Retry(ctx context.Context, id int64) error {
	tag, err := r.db.Exec(ctx, `UPDATE notifications SET status='pending', attempts=0, last_error='', next_attempt_at=now()
		WHERE id=$1 AND status IN ('failed', 'skipped')`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: повторить можно только неотправленное уведомление", ErrStatusChanged)
	}
	return err
}

// ---- привязка Telegram ----

func (r *NotificationRepository) CreateLinkToken(ctx context.Context, token, userID string, expires time.Time) error {
	_, err := r.db.Exec(ctx, `INSERT INTO telegram_link_tokens (token, user_id, expires_at) VALUES ($1, $2, $3)`, token, userID, expires)
	return err
}

type LinkToken struct {
	Token     string
	UserID    string
	ExpiresAt time.Time
	UsedAt    *time.Time
}

// UseLinkToken в одной транзакции проверяет токен функцией check, привязывает чат и помечает токен использованным.
func (r *NotificationRepository) UseLinkToken(ctx context.Context, token string, chatID int64, check func(LinkToken) error) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	var t LinkToken
	err = tx.QueryRow(ctx, `SELECT token, user_id, expires_at, used_at FROM telegram_link_tokens WHERE token=$1 FOR UPDATE`, token).
		Scan(&t.Token, &t.UserID, &t.ExpiresAt, &t.UsedAt)
	if err != nil {
		return "", notFound(err)
	}
	if err := check(t); err != nil {
		return "", err
	}
	// один чат — один профиль: отвязываем чат от прежнего владельца
	if _, err := tx.Exec(ctx, `UPDATE users SET telegram_chat_id=NULL WHERE telegram_chat_id=$1 AND id<>$2`, chatID, t.UserID); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET telegram_chat_id=$1 WHERE id=$2`, chatID, t.UserID); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `UPDATE telegram_link_tokens SET used_at=now() WHERE token=$1`, token); err != nil {
		return "", err
	}
	return t.UserID, tx.Commit(ctx)
}
