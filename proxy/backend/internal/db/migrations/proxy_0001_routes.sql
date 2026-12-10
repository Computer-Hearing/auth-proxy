CREATE SCHEMA IF NOT EXISTS proxy;

CREATE TABLE IF NOT EXISTS proxy.proxy_routes (
    id BIGSERIAL PRIMARY KEY,
    host TEXT NOT NULL DEFAULT '',
    prefix TEXT NOT NULL,
    target TEXT NOT NULL,
    redirect BOOLEAN NOT NULL DEFAULT FALSE,
    strip_first_prefix BOOLEAN NOT NULL DEFAULT FALSE,
    auth_method TEXT NOT NULL DEFAULT 'session',
    required_roles TEXT[] NOT NULL DEFAULT '{}',
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    priority INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT proxy_routes_host_prefix_key UNIQUE (host, prefix),
    CONSTRAINT proxy_routes_auth_method_check CHECK (auth_method IN ('none', 'session'))
);

CREATE INDEX IF NOT EXISTS proxy.proxy_routes_enabled_idx ON proxy.proxy_routes (enabled);
CREATE INDEX IF NOT EXISTS proxy.proxy_routes_priority_idx ON proxy.proxy_routes (priority DESC);
