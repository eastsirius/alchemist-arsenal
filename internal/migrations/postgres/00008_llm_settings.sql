-- +goose Up
CREATE TABLE IF NOT EXISTS llm_settings (
    id              BIGINT PRIMARY KEY CHECK (id = 1),
    enabled         BOOLEAN     NOT NULL DEFAULT FALSE,
    base_url        TEXT        NOT NULL DEFAULT '',
    model           VARCHAR(128) NOT NULL DEFAULT '',
    api_key_cipher  TEXT        NOT NULL DEFAULT '',
    api_key_hint    VARCHAR(32) NOT NULL DEFAULT '',
    vision_enabled  BOOLEAN     NOT NULL DEFAULT FALSE,
    timeout_seconds INTEGER     NOT NULL DEFAULT 60,
    updated_by      BIGINT      NOT NULL DEFAULT 0,
    updated_at      TIMESTAMPTZ NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS llm_settings;
