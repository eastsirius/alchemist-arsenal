-- +goose Up
CREATE TABLE IF NOT EXISTS item_classes (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    workspace_id     INTEGER NOT NULL,
    name             TEXT    NOT NULL,
    description      TEXT    NOT NULL DEFAULT '',
    detail_md        TEXT    NOT NULL DEFAULT '',
    unit_price_cents INTEGER NOT NULL DEFAULT 0,
    status           TEXT    NOT NULL DEFAULT 'normal',
    preview_key      TEXT    NOT NULL DEFAULT '',
    preview_mime     TEXT    NOT NULL DEFAULT '',
    preview_size     INTEGER NOT NULL DEFAULT 0,
    created_at       DATETIME NOT NULL,
    updated_at       DATETIME NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_item_classes_ws_name ON item_classes (workspace_id, name);
CREATE INDEX IF NOT EXISTS idx_item_classes_ws_status ON item_classes (workspace_id, status);

CREATE TABLE IF NOT EXISTS item_class_tags (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    workspace_id  INTEGER NOT NULL,
    item_class_id INTEGER NOT NULL,
    label_id      INTEGER NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_item_class_tags_class_label ON item_class_tags (item_class_id, label_id);
CREATE INDEX IF NOT EXISTS idx_item_class_tags_label ON item_class_tags (label_id);
CREATE INDEX IF NOT EXISTS idx_item_class_tags_ws ON item_class_tags (workspace_id, item_class_id);

CREATE TABLE IF NOT EXISTS item_class_attachments (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    workspace_id  INTEGER NOT NULL,
    item_class_id INTEGER NOT NULL,
    kind          TEXT    NOT NULL,
    name          TEXT    NOT NULL,
    object_key    TEXT    NOT NULL DEFAULT '',
    mime          TEXT    NOT NULL DEFAULT '',
    size_bytes    INTEGER NOT NULL DEFAULT 0,
    ref_path      TEXT    NOT NULL DEFAULT '',
    created_by    INTEGER NOT NULL,
    created_at    DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_item_class_attachments_class ON item_class_attachments (item_class_id);
CREATE INDEX IF NOT EXISTS idx_item_class_attachments_ws ON item_class_attachments (workspace_id);

CREATE TABLE IF NOT EXISTS items (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    workspace_id        INTEGER NOT NULL,
    uid                 TEXT    NOT NULL,
    item_class_id       INTEGER NOT NULL,
    remark              TEXT    NOT NULL DEFAULT '',
    status              TEXT    NOT NULL DEFAULT 'normal',
    container_id        INTEGER NOT NULL,
    outbound_status     TEXT    NOT NULL DEFAULT 'in_stock',
    attached_to_item_id INTEGER,
    created_at          DATETIME NOT NULL,
    updated_at          DATETIME NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_items_uid ON items (uid);
CREATE INDEX IF NOT EXISTS idx_items_ws_class ON items (workspace_id, item_class_id);
CREATE INDEX IF NOT EXISTS idx_items_ws_container ON items (workspace_id, container_id);
CREATE INDEX IF NOT EXISTS idx_items_ws_attached ON items (workspace_id, attached_to_item_id);
CREATE INDEX IF NOT EXISTS idx_items_ws_status_outbound ON items (workspace_id, status, outbound_status);

CREATE TABLE IF NOT EXISTS item_logs (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    workspace_id       INTEGER NOT NULL,
    entity_type        TEXT    NOT NULL,
    entity_id          INTEGER NOT NULL,
    action             TEXT    NOT NULL,
    actor_user_id      INTEGER NOT NULL,
    actor_username     TEXT    NOT NULL,
    actor_display_name TEXT    NOT NULL,
    remark             TEXT    NOT NULL DEFAULT '',
    changes_json       TEXT    NOT NULL DEFAULT '[]',
    created_at         DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_item_logs_entity ON item_logs (workspace_id, entity_type, entity_id, created_at);
CREATE INDEX IF NOT EXISTS idx_item_logs_ws_created ON item_logs (workspace_id, created_at);

-- +goose Down
DROP TABLE IF EXISTS item_logs;
DROP TABLE IF EXISTS items;
DROP TABLE IF EXISTS item_class_attachments;
DROP TABLE IF EXISTS item_class_tags;
DROP TABLE IF EXISTS item_classes;
