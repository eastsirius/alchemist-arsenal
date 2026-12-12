-- +goose Up
CREATE TABLE IF NOT EXISTS item_classes (
    id               BIGSERIAL PRIMARY KEY,
    workspace_id     BIGINT        NOT NULL,
    name             VARCHAR(128)  NOT NULL,
    description      VARCHAR(1024) NOT NULL DEFAULT '',
    detail_md        TEXT          NOT NULL DEFAULT '',
    unit_price_cents BIGINT        NOT NULL DEFAULT 0,
    status           VARCHAR(16)   NOT NULL DEFAULT 'normal',
    preview_key      VARCHAR(255)  NOT NULL DEFAULT '',
    preview_mime     VARCHAR(64)   NOT NULL DEFAULT '',
    preview_size     BIGINT        NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ   NOT NULL,
    updated_at       TIMESTAMPTZ   NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_item_classes_ws_name ON item_classes (workspace_id, name);
CREATE INDEX IF NOT EXISTS idx_item_classes_ws_status ON item_classes (workspace_id, status);

CREATE TABLE IF NOT EXISTS item_class_tags (
    id            BIGSERIAL PRIMARY KEY,
    workspace_id  BIGINT NOT NULL,
    item_class_id BIGINT NOT NULL,
    label_id      BIGINT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_item_class_tags_class_label ON item_class_tags (item_class_id, label_id);
CREATE INDEX IF NOT EXISTS idx_item_class_tags_label ON item_class_tags (label_id);
CREATE INDEX IF NOT EXISTS idx_item_class_tags_ws ON item_class_tags (workspace_id, item_class_id);

CREATE TABLE IF NOT EXISTS item_class_attachments (
    id            BIGSERIAL PRIMARY KEY,
    workspace_id  BIGINT        NOT NULL,
    item_class_id BIGINT        NOT NULL,
    kind          VARCHAR(16)   NOT NULL,
    name          VARCHAR(255)  NOT NULL,
    object_key    VARCHAR(255)  NOT NULL DEFAULT '',
    mime          VARCHAR(64)   NOT NULL DEFAULT '',
    size_bytes    BIGINT        NOT NULL DEFAULT 0,
    ref_path      VARCHAR(1024) NOT NULL DEFAULT '',
    created_by    BIGINT        NOT NULL,
    created_at    TIMESTAMPTZ   NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_item_class_attachments_class ON item_class_attachments (item_class_id);
CREATE INDEX IF NOT EXISTS idx_item_class_attachments_ws ON item_class_attachments (workspace_id);

CREATE TABLE IF NOT EXISTS items (
    id                  BIGSERIAL PRIMARY KEY,
    workspace_id        BIGINT        NOT NULL,
    uid                 VARCHAR(32)   NOT NULL,
    item_class_id       BIGINT        NOT NULL,
    remark              VARCHAR(1024) NOT NULL DEFAULT '',
    status              VARCHAR(16)   NOT NULL DEFAULT 'normal',
    container_id        BIGINT        NOT NULL,
    outbound_status     VARCHAR(16)   NOT NULL DEFAULT 'in_stock',
    attached_to_item_id BIGINT,
    created_at          TIMESTAMPTZ   NOT NULL,
    updated_at          TIMESTAMPTZ   NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_items_uid ON items (uid);
CREATE INDEX IF NOT EXISTS idx_items_ws_class ON items (workspace_id, item_class_id);
CREATE INDEX IF NOT EXISTS idx_items_ws_container ON items (workspace_id, container_id);
CREATE INDEX IF NOT EXISTS idx_items_ws_attached ON items (workspace_id, attached_to_item_id);
CREATE INDEX IF NOT EXISTS idx_items_ws_status_outbound ON items (workspace_id, status, outbound_status);

CREATE TABLE IF NOT EXISTS item_logs (
    id                 BIGSERIAL PRIMARY KEY,
    workspace_id       BIGINT      NOT NULL,
    entity_type        VARCHAR(16) NOT NULL,
    entity_id          BIGINT      NOT NULL,
    action             VARCHAR(32) NOT NULL,
    actor_user_id      BIGINT      NOT NULL,
    actor_username     VARCHAR(64) NOT NULL,
    actor_display_name VARCHAR(128) NOT NULL,
    remark             VARCHAR(500) NOT NULL DEFAULT '',
    changes_json       TEXT        NOT NULL DEFAULT '[]',
    created_at         TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_item_logs_entity ON item_logs (workspace_id, entity_type, entity_id, created_at);
CREATE INDEX IF NOT EXISTS idx_item_logs_ws_created ON item_logs (workspace_id, created_at);

-- +goose Down
DROP TABLE IF EXISTS item_logs;
DROP TABLE IF EXISTS items;
DROP TABLE IF EXISTS item_class_attachments;
DROP TABLE IF EXISTS item_class_tags;
DROP TABLE IF EXISTS item_classes;
