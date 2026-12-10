CREATE SCHEMA IF NOT EXISTS auth;

CREATE TABLE IF NOT EXISTS auth.roles (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    rank INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO auth.roles (name, rank) VALUES
    ('user', 10),
    ('admin', 20),
    ('superadmin', 30)
ON CONFLICT (name) DO UPDATE SET rank = EXCLUDED.rank;

CREATE TABLE IF NOT EXISTS auth.users (
    id BIGSERIAL PRIMARY KEY,
    login TEXT NOT NULL,
    email TEXT NOT NULL DEFAULT '',
    full_name TEXT NOT NULL DEFAULT '',
    password_hash TEXT NOT NULL,
    role_id BIGINT NOT NULL REFERENCES auth.roles(id),
    disabled BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_login_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS auth.users_login_lower_uidx ON auth.users (lower(login));
CREATE INDEX IF NOT EXISTS auth.users_role_id_idx ON auth.users (role_id);

CREATE TABLE IF NOT EXISTS auth.audit_log (
    id BIGSERIAL PRIMARY KEY,
    actor_id BIGINT REFERENCES auth.users(id) ON DELETE SET NULL,
    action TEXT NOT NULL,
    entity TEXT NOT NULL,
    entity_id TEXT NOT NULL DEFAULT '',
    before JSONB,
    after JSONB,
    ip INET,
    user_agent TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS auth.audit_log_created_at_idx ON auth.audit_log (created_at DESC);
CREATE INDEX IF NOT EXISTS auth.audit_log_actor_id_idx ON auth.audit_log (actor_id);
CREATE INDEX IF NOT EXISTS auth.audit_log_entity_idx ON auth.audit_log (entity, entity_id);
