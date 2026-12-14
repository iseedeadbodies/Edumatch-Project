-- Приглашения/отклики и peer review.

-- kind: invite — автор пригласил студента; application — студент сам откликнулся на роль.
CREATE TABLE invitations (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id   UUID NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    role_id      UUID NOT NULL REFERENCES project_roles (id) ON DELETE CASCADE,
    user_id      UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind         TEXT NOT NULL CHECK (kind IN ('invite', 'application')),
    status       TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'declined', 'cancelled')),
    message      TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    responded_at TIMESTAMPTZ
);
-- не больше одного активного приглашения/отклика на студента в проекте
CREATE UNIQUE INDEX ux_invitations_pending ON invitations (project_id, user_id) WHERE status = 'pending';
CREATE INDEX ix_invitations_user ON invitations (user_id, status);

-- Оценка навыка участника другим участником после завершения проекта.
-- Уникальный ключ не даёт оценить один и тот же навык одного человека дважды.
CREATE TABLE peer_reviews (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    reviewer_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    reviewee_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    skill_id    INT  NOT NULL REFERENCES skills (id) ON DELETE CASCADE,
    score       SMALLINT NOT NULL CHECK (score BETWEEN 1 AND 5),
    comment     TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (project_id, reviewer_id, reviewee_id, skill_id),
    CHECK (reviewer_id <> reviewee_id)
);
CREATE INDEX ix_reviews_reviewee ON peer_reviews (reviewee_id, skill_id);
