-- +goose Up
CREATE TABLE IF NOT EXISTS users (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    auth_source        TEXT    NOT NULL,
    external_uid       TEXT,
    username           TEXT    NOT NULL,
    display_name       TEXT    NOT NULL DEFAULT '',
    password_hash      TEXT,
    is_platform_admin  INTEGER NOT NULL DEFAULT 0,
    is_disabled        INTEGER NOT NULL DEFAULT 0,
    created_at         DATETIME NOT NULL,
    updated_at         DATETIME NOT NULL,
    last_login_at      DATETIME
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_source_username
    ON users (auth_source, username);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_source_extuid
    ON users (auth_source, external_uid)
    WHERE external_uid IS NOT NULL;

CREATE TABLE IF NOT EXISTS sessions (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id       INTEGER NOT NULL,
    token_hash    TEXT    NOT NULL,
    expires_at    DATETIME NOT NULL,
    created_at    DATETIME NOT NULL,
    last_seen_at  DATETIME NOT NULL,
    ip            TEXT,
    user_agent    TEXT
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_sessions_token_hash ON sessions (token_hash);
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions (user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions (expires_at);

CREATE TABLE IF NOT EXISTS workspaces (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    name         TEXT    NOT NULL,
    description  TEXT    NOT NULL DEFAULT '',
    owner_id     INTEGER NOT NULL,
    global_role  TEXT    NOT NULL DEFAULT 'invisible',
    created_at   DATETIME NOT NULL,
    updated_at   DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_workspaces_owner_id ON workspaces (owner_id);

CREATE TABLE IF NOT EXISTS workspace_members (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    workspace_id  INTEGER NOT NULL,
    user_id       INTEGER NOT NULL,
    role          TEXT    NOT NULL,
    created_at    DATETIME NOT NULL,
    updated_at    DATETIME NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_member_ws_user ON workspace_members (workspace_id, user_id);
CREATE INDEX IF NOT EXISTS idx_member_user_id ON workspace_members (user_id);

CREATE TABLE IF NOT EXISTS workspace_invites (
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    workspace_id      INTEGER NOT NULL,
    username          TEXT    NOT NULL,
    role              TEXT    NOT NULL,
    invited_by_user   INTEGER NOT NULL,
    created_at        DATETIME NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_invite_ws_username ON workspace_invites (workspace_id, username);
CREATE INDEX IF NOT EXISTS idx_invite_username ON workspace_invites (username);

-- +goose Down
DROP TABLE IF EXISTS workspace_invites;
DROP TABLE IF EXISTS workspace_members;
DROP TABLE IF EXISTS workspaces;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;
