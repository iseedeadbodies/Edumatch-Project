-- Telegram: одноразовые ссылки привязки и журнал уведомлений.

CREATE TABLE telegram_link_tokens (
    token      TEXT PRIMARY KEY,
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Каждое уведомление сначала записывается сюда со статусом pending,
-- затем фоновый отправщик доставляет его и меняет статус:
-- sent — доставлено, failed — исчерпаны попытки, skipped — Telegram не привязан или уведомления выключены.
CREATE TABLE notifications (
    id              BIGSERIAL PRIMARY KEY,
    user_id         UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind            TEXT NOT NULL,
    text            TEXT NOT NULL,
    buttons         JSONB NOT NULL DEFAULT '[]',
    status          TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'failed', 'skipped')),
    attempts        INT  NOT NULL DEFAULT 0,
    last_error      TEXT NOT NULL DEFAULT '',
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    sent_at         TIMESTAMPTZ,
    dedupe_key      TEXT UNIQUE -- защита от повторных напоминаний
);
CREATE INDEX ix_notifications_due ON notifications (next_attempt_at) WHERE status = 'pending';
CREATE INDEX ix_notifications_user ON notifications (user_id, created_at DESC);
