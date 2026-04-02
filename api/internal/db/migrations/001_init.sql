-- Enable pgcrypto for gen_random_uuid() and gen_random_bytes()
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email       TEXT UNIQUE,
    password    TEXT,
    telegram_id BIGINT UNIQUE,
    role        TEXT NOT NULL CHECK (role IN ('candidate','committee','admin')),
    locale      TEXT NOT NULL DEFAULT 'en',
    name        TEXT,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sessions (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    token        TEXT UNIQUE NOT NULL,
    refresh_token TEXT UNIQUE,
    user_id      UUID REFERENCES users(id) ON DELETE CASCADE,
    expires_at   TIMESTAMPTZ NOT NULL,
    created_at   TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS questions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    number      INT NOT NULL,
    technique   TEXT NOT NULL,
    dimension   INT NOT NULL,
    body        TEXT NOT NULL,
    context     TEXT,
    options     JSONB NOT NULL,
    active      BOOLEAN DEFAULT TRUE,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS attempts (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID REFERENCES users(id) ON DELETE SET NULL,
    invite_token TEXT,
    started_at   TIMESTAMPTZ DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    channel      TEXT CHECK (channel IN ('web','telegram')),
    locale       TEXT DEFAULT 'en'
);

CREATE TABLE IF NOT EXISTS answers (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    attempt_id   UUID REFERENCES attempts(id) ON DELETE CASCADE,
    question_id  UUID REFERENCES questions(id),
    rankings     JSONB NOT NULL,
    answered_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS analyses (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    attempt_id       UUID REFERENCES attempts(id) ON DELETE CASCADE UNIQUE,
    status           TEXT DEFAULT 'pending',
    dimension_scores JSONB,
    red_flags        JSONB,
    interview_recs   JSONB,
    consistency_score INT,
    raw_response     TEXT,
    tokens_used      INT,
    created_at       TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS invites (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    token       TEXT UNIQUE NOT NULL DEFAULT encode(gen_random_bytes(16), 'hex'),
    created_by  UUID REFERENCES users(id) ON DELETE SET NULL,
    used_by     UUID REFERENCES users(id) ON DELETE SET NULL,
    used_at     TIMESTAMPTZ,
    expires_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS essay_questions (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    number     INT NOT NULL,
    body       TEXT NOT NULL,
    dimension  INT NOT NULL,
    active     BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS essay_answers (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    attempt_id        UUID REFERENCES attempts(id) ON DELETE CASCADE,
    essay_question_id UUID REFERENCES essay_questions(id),
    response          TEXT NOT NULL,
    created_at        TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(attempt_id, essay_question_id)
);

CREATE TABLE IF NOT EXISTS schema_migrations (
    version     INT PRIMARY KEY,
    applied_at  TIMESTAMPTZ DEFAULT NOW()
);
