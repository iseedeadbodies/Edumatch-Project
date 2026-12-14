package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/edumatch/backend/internal/apperr"
)

// CheckLinkToken — одноразовую ссылку привязки Telegram можно использовать один раз и только до истечения срока.
func CheckLinkToken(expiresAt time.Time, usedAt *time.Time, now time.Time) error {
	if usedAt != nil {
		return apperr.Unprocessable("эта ссылка уже использована — получите новую в профиле на сайте")
	}
	if !now.Before(expiresAt) {
		return apperr.Unprocessable("срок действия ссылки истёк — получите новую в профиле на сайте")
	}
	return nil
}

// RetryDelay — экспоненциальная задержка перед повтором: base, 2·base, 4·base, ...
// Возвращает false, если попытки исчерпаны и уведомление нужно пометить как failed.
func RetryDelay(attempts, maxAttempts int, base time.Duration) (time.Duration, bool) {
	if attempts >= maxAttempts {
		return 0, false
	}
	shift := attempts - 1
	if shift < 0 {
		shift = 0
	}
	return base * time.Duration(1<<shift), true
}

// Данные inline-кнопок приглашения: "inv:accept:<id>" / "inv:decline:<id>".
const callbackInvitePrefix = "inv"

func InvitationCallback(action, invitationID string) string {
	return fmt.Sprintf("%s:%s:%s", callbackInvitePrefix, action, invitationID)
}

// ParseInvitationCallback разбирает данные нажатой кнопки.
func ParseInvitationCallback(data string) (action, invitationID string, err error) {
	parts := strings.Split(data, ":")
	if len(parts) != 3 || parts[0] != callbackInvitePrefix {
		return "", "", apperr.BadRequest("неизвестная кнопка")
	}
	if parts[1] != ActionAccept && parts[1] != ActionDecline {
		return "", "", apperr.BadRequest("неизвестное действие")
	}
	if parts[2] == "" {
		return "", "", apperr.BadRequest("нет идентификатора приглашения")
	}
	return parts[1], parts[2], nil
}
