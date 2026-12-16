-- +goose Up
CREATE TABLE IF NOT EXISTS llm_settings (
    id              INTEGER PRIMARY KEY CHECK (id = 1),
    enabled         INTEGER NOT NULL DEFAULT 0,
    base_url        TEXT    NOT NULL DEFAULT '',
    model           TEXT    NOT NULL DEFAULT '',
    api_key_cipher  TEXT    NOT NULL DEFAULT '',
    api_key_hint    TEXT    NOT NULL DEFAULT '',
    vision_enabled  INTEGER NOT NULL DEFAULT 0,
    timeout_seconds INTEGER NOT NULL DEFAULT 60,
    updated_by      INTEGER NOT NULL DEFAULT 0,
    updated_at      DATETIME NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS llm_settings;
