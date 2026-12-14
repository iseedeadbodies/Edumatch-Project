package config

import (
	"testing"
	"time"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestFromEnv_Defaults(t *testing.T) {
	cfg, err := FromEnv(env(map[string]string{"DATABASE_URL": "postgres://x", "JWT_SECRET": "s"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8080" || cfg.JWTTTL != 24*time.Hour || cfg.Matching.TeamVariants != 3 {
		t.Fatalf("неверные значения по умолчанию: %+v", cfg)
	}
	if cfg.Telegram.Enabled() {
		t.Error("без токена бот должен быть выключен")
	}
}

func TestFromEnv_RequiresSecrets(t *testing.T) {
	if _, err := FromEnv(env(map[string]string{"DATABASE_URL": "postgres://x"})); err == nil {
		t.Error("без JWT_SECRET конфиг не должен загружаться")
	}
}

func TestFromEnv_InvalidNumber(t *testing.T) {
	_, err := FromEnv(env(map[string]string{"DATABASE_URL": "x", "JWT_SECRET": "s", "NOTIFY_MAX_ATTEMPTS": "пять"}))
	if err == nil {
		t.Error("ожидали ошибку для нечислового значения")
	}
}

func TestFromEnvLegacyOriginAndPublicURL(t *testing.T) {
	env := map[string]string{
		"DATABASE_URL":   "postgres://x",
		"JWT_SECRET":     "secret",
		"ALLOWED_ORIGIN": "https://site.example",
	}
	cfg, err := FromEnv(func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.AllowedOrigins) != 1 || cfg.AllowedOrigins[0] != "https://site.example" {
		t.Fatalf("ALLOWED_ORIGIN не подхвачен: %v", cfg.AllowedOrigins)
	}
	if cfg.PublicURL != "https://site.example" {
		t.Fatalf("PUBLIC_URL по умолчанию = %q", cfg.PublicURL)
	}
	if !cfg.SeedOnEmpty {
		t.Fatal("SEED_ON_EMPTY по умолчанию должен быть включён")
	}
}
