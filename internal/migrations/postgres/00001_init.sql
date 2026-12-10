-- +goose Up
CREATE TABLE IF NOT EXISTS users (
    id                 BIGSERIAL PRIMARY KEY,
    auth_source        VARCHAR(16)  NOT NULL,
    external_uid       VARCHAR(64),
    username           VARCHAR(64)  NOT NULL,
    display_name       VARCHAR(128) NOT NULL DEFAULT '',
    password_hash      VARCHAR(255),
    is_platform_admin  BOOLEAN      NOT NULL DEFAULT FALSE,
    is_disabled        BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at         TIMESTAMPTZ  NOT NULL,
    updated_at         TIMESTAMPTZ  NOT NULL,
    last_login_at      TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_source_username
    ON users (auth_source, username);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_source_extuid
    ON users (auth_source, external_uid)
    WHERE external_uid IS NOT NULL;

CREATE TABLE IF NOT EXISTS sessions (
    id            BIGSERIAL PRIMARY KEY,
    user_id       BIGINT       NOT NULL,
    token_hash    VARCHAR(64)  NOT NULL,
    expires_at    TIMESTAMPTZ  NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL,
    last_seen_at  TIMESTAMPTZ  NOT NULL,
    ip            VARCHAR(64),
    user_agent    VARCHAR(255)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_sessions_token_hash ON sessions (token_hash);
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions (user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions (expires_at);

CREATE TABLE IF NOT EXISTS workspaces (
    id           BIGSERIAL PRIMARY KEY,
    name         VARCHAR(128)  NOT NULL,
    description  VARCHAR(1024) NOT NULL DEFAULT '',
    owner_id     BIGINT        NOT NULL,
    global_role  VARCHAR(16)   NOT NULL DEFAULT 'invisible',
    created_at   TIMESTAMPTZ   NOT NULL,
    updated_at   TIMESTAMPTZ   NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_workspaces_owner_id ON workspaces (owner_id);

CREATE TABLE IF NOT EXISTS workspace_members (
    id            BIGSERIAL PRIMARY KEY,
    workspace_id  BIGINT      NOT NULL,
    user_id       BIGINT      NOT NULL,
    role          VARCHAR(16) NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_member_ws_user ON workspace_members (workspace_id, user_id);
CREATE INDEX IF NOT EXISTS idx_member_user_id ON workspace_members (user_id);

CREATE TABLE IF NOT EXISTS workspace_invites (
    id                BIGSERIAL PRIMARY KEY,
    workspace_id      BIGINT      NOT NULL,
    username          VARCHAR(64) NOT NULL,
    role              VARCHAR(16) NOT NULL,
    invited_by_user   BIGINT      NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_invite_ws_username ON workspace_invites (workspace_id, username);
CREATE INDEX IF NOT EXISTS idx_invite_username ON workspace_invites (username);

-- +goose Down
DROP TABLE IF EXISTS workspace_invites;
DROP TABLE IF EXISTS workspace_members;
DROP TABLE IF EXISTS workspaces;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;
