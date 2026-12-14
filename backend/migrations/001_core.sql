-- Базовая схема: пользователи, навыки, портфолио, проекты с ролями, чат.
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email          TEXT NOT NULL UNIQUE,
    password_hash  TEXT NOT NULL,
    full_name      TEXT NOT NULL,
    role           TEXT NOT NULL DEFAULT 'student' CHECK (role IN ('student', 'author', 'admin')),
    university     TEXT NOT NULL DEFAULT '',
    course         INT  NOT NULL DEFAULT 0 CHECK (course BETWEEN 0 AND 6),
    about_me       TEXT NOT NULL DEFAULT '',
    github_url     TEXT NOT NULL DEFAULT '',
    portfolio_url  TEXT NOT NULL DEFAULT '',
    hours_per_week INT  NOT NULL DEFAULT 0 CHECK (hours_per_week BETWEEN 0 AND 60),
    telegram_chat_id      BIGINT UNIQUE,
    notifications_enabled BOOLEAN NOT NULL DEFAULT true,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE skills (
    id   SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

-- Навык студента: уровень 1–5 и подтверждение.
-- evidence_type — чем подтверждается навык; verified — подтверждение принято
-- (куратором для github/portfolio/certificate или автоматически после peer review).
CREATE TABLE user_skills (
    user_id       UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    skill_id      INT  NOT NULL REFERENCES skills (id) ON DELETE CASCADE,
    level         SMALLINT NOT NULL CHECK (level BETWEEN 1 AND 5),
    evidence_type TEXT NOT NULL DEFAULT '' CHECK (evidence_type IN ('', 'github', 'portfolio', 'certificate', 'peer_review')),
    evidence_url  TEXT NOT NULL DEFAULT '',
    verified      BOOLEAN NOT NULL DEFAULT false,
    verified_at   TIMESTAMPTZ,
    PRIMARY KEY (user_id, skill_id)
);

CREATE TABLE portfolio_items (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title       TEXT NOT NULL,
    url         TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ix_portfolio_user ON portfolio_items (user_id);

CREATE TABLE projects (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status      TEXT NOT NULL DEFAULT 'recruiting'
                CHECK (status IN ('draft', 'recruiting', 'in_progress', 'completed', 'cancelled')),
    starts_on   DATE,
    deadline    DATE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ix_projects_status ON projects (status);
CREATE INDEX ix_projects_owner ON projects (owner_id);

-- Роль в проекте: сколько мест и сколько часов в неделю нужно.
CREATE TABLE project_roles (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id     UUID NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    title          TEXT NOT NULL,
    description    TEXT NOT NULL DEFAULT '',
    hours_per_week INT  NOT NULL CHECK (hours_per_week BETWEEN 1 AND 60),
    slots          INT  NOT NULL DEFAULT 1 CHECK (slots BETWEEN 1 AND 10),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ix_roles_project ON project_roles (project_id);

-- Требуемый навык роли: минимальный уровень и вес в итоговой оценке.
CREATE TABLE role_requirements (
    role_id   UUID NOT NULL REFERENCES project_roles (id) ON DELETE CASCADE,
    skill_id  INT  NOT NULL REFERENCES skills (id) ON DELETE CASCADE,
    min_level SMALLINT NOT NULL CHECK (min_level BETWEEN 1 AND 5),
    weight    SMALLINT NOT NULL CHECK (weight BETWEEN 1 AND 10),
    PRIMARY KEY (role_id, skill_id)
);

-- Утверждённый состав команды: студент занимает одно место в одной роли проекта.
CREATE TABLE team_members (
    project_id UUID NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role_id    UUID NOT NULL REFERENCES project_roles (id) ON DELETE CASCADE,
    joined_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (project_id, user_id)
);
CREATE INDEX ix_team_role ON team_members (role_id);

CREATE TABLE messages (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    content    TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ix_messages_project ON messages (project_id, created_at);
