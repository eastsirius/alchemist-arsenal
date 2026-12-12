-- +goose Up
CREATE TABLE IF NOT EXISTS label_types (
    id           BIGSERIAL PRIMARY KEY,
    workspace_id BIGINT        NOT NULL,
    name         VARCHAR(64)   NOT NULL,
    description  VARCHAR(1024) NOT NULL DEFAULT '',
    sort_order   INTEGER       NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ   NOT NULL,
    updated_at   TIMESTAMPTZ   NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_label_types_ws_name ON label_types (workspace_id, name);
CREATE INDEX IF NOT EXISTS idx_label_types_ws ON label_types (workspace_id, sort_order);

CREATE TABLE IF NOT EXISTS labels (
    id            BIGSERIAL PRIMARY KEY,
    workspace_id  BIGINT        NOT NULL,
    label_type_id BIGINT        NOT NULL,
    parent_id     BIGINT        NOT NULL DEFAULT 0,
    name          VARCHAR(64)   NOT NULL,
    description   VARCHAR(1024) NOT NULL DEFAULT '',
    icon_kind     VARCHAR(16)   NOT NULL DEFAULT 'builtin',
    icon_builtin  VARCHAR(64)   NOT NULL DEFAULT '',
    icon_id       BIGINT,
    sort_order    INTEGER       NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ   NOT NULL,
    updated_at    TIMESTAMPTZ   NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_labels_type_parent_name ON labels (label_type_id, parent_id, name);
CREATE INDEX IF NOT EXISTS idx_labels_ws_type ON labels (workspace_id, label_type_id);
CREATE INDEX IF NOT EXISTS idx_labels_parent ON labels (parent_id);

CREATE TABLE IF NOT EXISTS label_icons (
    id            BIGSERIAL PRIMARY KEY,
    workspace_id  BIGINT        NOT NULL,
    object_key    VARCHAR(255)  NOT NULL,
    mime          VARCHAR(64)   NOT NULL,
    size_bytes    BIGINT        NOT NULL,
    original_name VARCHAR(255)  NOT NULL DEFAULT '',
    created_by    BIGINT        NOT NULL,
    created_at    TIMESTAMPTZ   NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_label_icons_ws ON label_icons (workspace_id);

-- +goose Down
DROP TABLE IF EXISTS label_icons;
DROP TABLE IF EXISTS labels;
DROP TABLE IF EXISTS label_types;
