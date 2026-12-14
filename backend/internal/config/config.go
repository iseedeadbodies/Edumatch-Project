// Package config читает все настройки приложения из переменных окружения (.env).
// Любое «магическое число» (таймеры, веса подбора, лимиты) задаётся здесь.
package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	JWTTTL         time.Duration
	AllowedOrigins []string
	MigrateOnStart bool
	SeedOnEmpty    bool   // заполнить демо-данными, если в базе нет пользователей
	PublicURL      string // адрес сайта для ссылок в Telegram

	Limits   LimitsConfig
	Matching MatchingConfig
	Review   ReviewConfig
	Telegram TelegramConfig
	Notify   NotifyConfig
}

// LimitsConfig — размеры страниц и ограничения.
type LimitsConfig struct {
	ProjectsPageSize int
	UsersListLimit   int
	ChatHistoryLimit int
	ChatMaxLength    int
}

// MatchingConfig — параметры алгоритма подбора кандидатов.
type MatchingConfig struct {
	MaxLevel            int     // максимальный уровень навыка (шкала 1..MaxLevel)
	UnverifiedFactor    float64 // множитель для неподтверждённого навыка (0..1)
	BelowMinPenalty     float64 // множитель, если уровень ниже минимального для роли
	HoursPenalty        float64 // множитель, если студент не может выделить нужные часы
	MinTeamMatchPercent float64 // ниже этого процента кандидат не попадает в вариант команды
	TeamVariants        int     // сколько вариантов команды строить
	CandidatesLimit     int     // сколько кандидатов показывать в рейтинге
}

// ReviewConfig — правила peer review.
type ReviewConfig struct {
	ConfirmMinScore float64 // средняя оценка, начиная с которой навык считается подтверждённым
	ConfirmMinCount int     // сколько оценок нужно для подтверждения
}

type TelegramConfig struct {
	BotToken     string
	BotUsername  string
	APIBaseURL   string
	LinkTokenTTL time.Duration
	PollTimeout  time.Duration
}

func (t TelegramConfig) Enabled() bool { return t.BotToken != "" }

// NotifyConfig — доставка уведомлений и напоминания по расписанию.
type NotifyConfig struct {
	DispatchInterval     time.Duration
	MaxAttempts          int
	RetryBaseDelay       time.Duration
	ReminderInterval     time.Duration
	DeadlineRemindBefore time.Duration
	InviteRemindAfter    time.Duration
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("файл .env не найден, используются переменные окружения системы")
	}
	cfg, err := FromEnv(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}
	return cfg
}

// FromEnv собирает конфиг из произвольного источника переменных (удобно для тестов).
func FromEnv(get func(string) string) (*Config, error) {
	r := reader{get: get}
	cfg := &Config{
		Port:        r.str("PORT", "8080"),
		DatabaseURL: r.str("DATABASE_URL", ""),
		JWTSecret:   r.str("JWT_SECRET", ""),
		JWTTTL:      r.hours("JWT_TTL_HOURS", 24),
		// ALLOWED_ORIGIN — имя переменной из первой версии проекта, оставлено для совместимости.
		AllowedOrigins: r.list("ALLOWED_ORIGINS", r.str("ALLOWED_ORIGIN", "http://localhost:5173")),
		MigrateOnStart: r.boolean("MIGRATE_ON_START", true),
		SeedOnEmpty:    r.boolean("SEED_ON_EMPTY", true),
		Limits: LimitsConfig{
			ProjectsPageSize: r.integer("PROJECTS_PAGE_SIZE", 12),
			UsersListLimit:   r.integer("USERS_LIST_LIMIT", 100),
			ChatHistoryLimit: r.integer("CHAT_HISTORY_LIMIT", 200),
			ChatMaxLength:    r.integer("CHAT_MAX_LENGTH", 2000),
		},
		Matching: MatchingConfig{
			MaxLevel:            r.integer("MATCH_MAX_LEVEL", 5),
			UnverifiedFactor:    r.float("MATCH_UNVERIFIED_FACTOR", 0.7),
			BelowMinPenalty:     r.float("MATCH_BELOW_MIN_PENALTY", 0.5),
			HoursPenalty:        r.float("MATCH_HOURS_PENALTY", 0.8),
			MinTeamMatchPercent: r.float("MATCH_MIN_TEAM_PERCENT", 30),
			TeamVariants:        r.integer("MATCH_TEAM_VARIANTS", 3),
			CandidatesLimit:     r.integer("MATCH_CANDIDATES_LIMIT", 20),
		},
		Review: ReviewConfig{
			ConfirmMinScore: r.float("REVIEW_CONFIRM_MIN_SCORE", 4),
			ConfirmMinCount: r.integer("REVIEW_CONFIRM_MIN_COUNT", 1),
		},
		Telegram: TelegramConfig{
			BotToken:     r.str("TELEGRAM_BOT_TOKEN", ""),
			BotUsername:  r.str("TELEGRAM_BOT_USERNAME", ""),
			APIBaseURL:   r.str("TELEGRAM_API_URL", "https://api.telegram.org"),
			LinkTokenTTL: r.minutes("TELEGRAM_LINK_TTL_MINUTES", 15),
			PollTimeout:  time.Duration(r.integer("TELEGRAM_POLL_TIMEOUT_SECONDS", 30)) * time.Second,
		},
		Notify: NotifyConfig{
			DispatchInterval:     time.Duration(r.integer("NOTIFY_DISPATCH_INTERVAL_SECONDS", 10)) * time.Second,
			MaxAttempts:          r.integer("NOTIFY_MAX_ATTEMPTS", 5),
			RetryBaseDelay:       time.Duration(r.integer("NOTIFY_RETRY_BASE_SECONDS", 30)) * time.Second,
			ReminderInterval:     r.minutes("REMINDER_INTERVAL_MINUTES", 60),
			DeadlineRemindBefore: r.hours("REMINDER_DEADLINE_BEFORE_HOURS", 72),
			InviteRemindAfter:    r.hours("REMINDER_INVITE_AFTER_HOURS", 24),
		},
	}
	if r.err != nil {
		return nil, r.err
	}
	cfg.PublicURL = strings.TrimRight(r.str("PUBLIC_URL", defaultPublicURL(cfg.AllowedOrigins)), "/")
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL не задан")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET не задан")
	}
	if cfg.Matching.UnverifiedFactor <= 0 || cfg.Matching.UnverifiedFactor >= 1 {
		return nil, fmt.Errorf("MATCH_UNVERIFIED_FACTOR должен быть в диапазоне (0, 1)")
	}
	return cfg, nil
}

type reader struct {
	get func(string) string
	err error
}

func (r *reader) str(key, def string) string {
	if v := strings.TrimSpace(r.get(key)); v != "" {
		return v
	}
	return def
}

func (r *reader) integer(key string, def int) int {
	v := r.get(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil && r.err == nil {
		r.err = fmt.Errorf("%s: ожидается целое число, получено %q", key, v)
	}
	return n
}

func (r *reader) float(key string, def float64) float64 {
	v := r.get(key)
	if v == "" {
		return def
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil && r.err == nil {
		r.err = fmt.Errorf("%s: ожидается число, получено %q", key, v)
	}
	return n
}

func (r *reader) boolean(key string, def bool) bool {
	v := r.get(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil && r.err == nil {
		r.err = fmt.Errorf("%s: ожидается true/false, получено %q", key, v)
	}
	return b
}

func (r *reader) hours(key string, def int) time.Duration {
	return time.Duration(r.integer(key, def)) * time.Hour
}

func (r *reader) minutes(key string, def int) time.Duration {
	return time.Duration(r.integer(key, def)) * time.Minute
}

func (r *reader) list(key, def string) []string {
	var out []string
	for _, p := range strings.Split(r.str(key, def), ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// defaultPublicURL берёт адрес сайта из первого разрешённого origin, если PUBLIC_URL не задан.
func defaultPublicURL(origins []string) string {
	for _, o := range origins {
		if o != "*" {
			return o
		}
	}
	return "http://localhost:5173"
}
