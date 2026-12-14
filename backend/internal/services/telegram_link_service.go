package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/config"
	"github.com/edumatch/backend/internal/domain"
	"github.com/edumatch/backend/internal/repositories"
)

type LinkTokenStore interface {
	CreateLinkToken(ctx context.Context, token, userID string, expires time.Time) error
	UseLinkToken(ctx context.Context, token string, chatID int64, check func(repositories.LinkToken) error) (string, error)
}

const linkTokenBytes = 16

type TelegramLinkService struct {
	tokens LinkTokenStore
	users  UserStore
	chats  interface {
		SetTelegramChat(ctx context.Context, id string, chatID *int64) error
	}
	cfg config.TelegramConfig
	now func() time.Time
}

func NewTelegramLinkService(tokens LinkTokenStore, users UserStore, chats interface {
	SetTelegramChat(ctx context.Context, id string, chatID *int64) error
}, cfg config.TelegramConfig) *TelegramLinkService {
	return &TelegramLinkService{tokens: tokens, users: users, chats: chats, cfg: cfg, now: time.Now}
}

type LinkInfo struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
}

// CreateLink выдаёт одноразовую ссылку вида https://t.me/<бот>?start=<токен>.
func (s *TelegramLinkService) CreateLink(ctx context.Context, userID string) (*LinkInfo, error) {
	if !s.cfg.Enabled() || s.cfg.BotUsername == "" {
		return nil, apperr.Unprocessable("Telegram-бот не настроен на сервере (TELEGRAM_BOT_TOKEN, TELEGRAM_BOT_USERNAME)")
	}
	buf := make([]byte, linkTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(buf)
	expires := s.now().Add(s.cfg.LinkTokenTTL)
	if err := s.tokens.CreateLinkToken(ctx, token, userID, expires); err != nil {
		return nil, err
	}
	return &LinkInfo{URL: "https://t.me/" + s.cfg.BotUsername + "?start=" + token, ExpiresAt: expires}, nil
}

// CompleteLink вызывается ботом на команду /start <токен>; возвращает имя привязанного пользователя.
func (s *TelegramLinkService) CompleteLink(ctx context.Context, token string, chatID int64) (string, error) {
	userID, err := s.tokens.UseLinkToken(ctx, token, chatID, func(t repositories.LinkToken) error {
		return domain.CheckLinkToken(t.ExpiresAt, t.UsedAt, s.now())
	})
	if errors.Is(err, repositories.ErrNotFound) {
		return "", apperr.NotFound("ссылка недействительна — получите новую в профиле на сайте")
	}
	if err != nil {
		return "", err
	}
	u, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return "", err
	}
	return u.FullName, nil
}

func (s *TelegramLinkService) Unlink(ctx context.Context, userID string) error {
	return s.chats.SetTelegramChat(ctx, userID, nil)
}
