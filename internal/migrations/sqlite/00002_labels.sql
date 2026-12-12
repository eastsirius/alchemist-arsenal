-- +goose Up
CREATE TABLE IF NOT EXISTS label_types (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    workspace_id INTEGER NOT NULL,
    name         TEXT    NOT NULL,
    description  TEXT    NOT NULL DEFAULT '',
    sort_order   INTEGER NOT NULL DEFAULT 0,
    created_at   DATETIME NOT NULL,
    updated_at   DATETIME NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_label_types_ws_name ON label_types (workspace_id, name);
CREATE INDEX IF NOT EXISTS idx_label_types_ws ON label_types (workspace_id, sort_order);

CREATE TABLE IF NOT EXISTS labels (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    workspace_id  INTEGER NOT NULL,
    label_type_id INTEGER NOT NULL,
    parent_id     INTEGER NOT NULL DEFAULT 0,
    name          TEXT    NOT NULL,
    description   TEXT    NOT NULL DEFAULT '',
    icon_kind     TEXT    NOT NULL DEFAULT 'builtin',
    icon_builtin  TEXT    NOT NULL DEFAULT '',
    icon_id       INTEGER,
    sort_order    INTEGER NOT NULL DEFAULT 0,
    created_at    DATETIME NOT NULL,
    updated_at    DATETIME NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_labels_type_parent_name ON labels (label_type_id, parent_id, name);
CREATE INDEX IF NOT EXISTS idx_labels_ws_type ON labels (workspace_id, label_type_id);
CREATE INDEX IF NOT EXISTS idx_labels_parent ON labels (parent_id);

CREATE TABLE IF NOT EXISTS label_icons (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    workspace_id  INTEGER NOT NULL,
    object_key    TEXT    NOT NULL,
    mime          TEXT    NOT NULL,
    size_bytes    INTEGER NOT NULL,
    original_name TEXT    NOT NULL DEFAULT '',
    created_by    INTEGER NOT NULL,
    created_at    DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_label_icons_ws ON label_icons (workspace_id);

-- +goose Down
DROP TABLE IF EXISTS label_icons;
DROP TABLE IF EXISTS labels;
DROP TABLE IF EXISTS label_types;
