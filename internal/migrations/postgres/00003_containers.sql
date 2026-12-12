-- +goose Up
CREATE TABLE IF NOT EXISTS container_types (
    id           BIGSERIAL PRIMARY KEY,
    workspace_id BIGINT        NOT NULL,
    name         VARCHAR(64)   NOT NULL,
    description  VARCHAR(1024) NOT NULL DEFAULT '',
    icon_kind    VARCHAR(16)   NOT NULL DEFAULT 'builtin',
    icon_builtin VARCHAR(64)   NOT NULL DEFAULT '',
    icon_id      BIGINT,
    sort_order   INTEGER       NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ   NOT NULL,
    updated_at   TIMESTAMPTZ   NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_container_types_ws_name ON container_types (workspace_id, name);
CREATE INDEX IF NOT EXISTS idx_container_types_ws ON container_types (workspace_id, sort_order);

CREATE TABLE IF NOT EXISTS containers (
    id                BIGSERIAL PRIMARY KEY,
    workspace_id      BIGINT        NOT NULL,
    container_type_id BIGINT        NOT NULL,
    parent_id         BIGINT        NOT NULL DEFAULT 0,
    name              VARCHAR(64)   NOT NULL,
    description       VARCHAR(1024) NOT NULL DEFAULT '',
    sort_order        INTEGER       NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ   NOT NULL,
    updated_at        TIMESTAMPTZ   NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_containers_ws_parent_name ON containers (workspace_id, parent_id, name);
CREATE INDEX IF NOT EXISTS idx_containers_ws_parent ON containers (workspace_id, parent_id);
CREATE INDEX IF NOT EXISTS idx_containers_type ON containers (container_type_id);

CREATE TABLE IF NOT EXISTS container_icons (
    id            BIGSERIAL PRIMARY KEY,
    workspace_id  BIGINT        NOT NULL,
    object_key    VARCHAR(255)  NOT NULL,
    mime          VARCHAR(64)   NOT NULL,
    size_bytes    BIGINT        NOT NULL,
    original_name VARCHAR(255)  NOT NULL DEFAULT '',
    created_by    BIGINT        NOT NULL,
    created_at    TIMESTAMPTZ   NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_container_icons_ws ON container_icons (workspace_id);

-- 为存量工作空间补齐内置货柜类型
INSERT INTO container_types (workspace_id, name, description, icon_kind, icon_builtin, sort_order, created_at, updated_at)
SELECT w.id, '柜子', '带门或抽屉的立式收纳柜', 'builtin', 'Box', 0, NOW(), NOW()
FROM workspaces w
WHERE NOT EXISTS (SELECT 1 FROM container_types t WHERE t.workspace_id = w.id AND t.name = '柜子');

INSERT INTO container_types (workspace_id, name, description, icon_kind, icon_builtin, sort_order, created_at, updated_at)
SELECT w.id, '箱子', '可移动的箱体容器', 'builtin', 'Suitcase', 1, NOW(), NOW()
FROM workspaces w
WHERE NOT EXISTS (SELECT 1 FROM container_types t WHERE t.workspace_id = w.id AND t.name = '箱子');

INSERT INTO container_types (workspace_id, name, description, icon_kind, icon_builtin, sort_order, created_at, updated_at)
SELECT w.id, '抽屉', '柜体内的抽屉单元', 'builtin', 'TakeawayBox', 2, NOW(), NOW()
FROM workspaces w
WHERE NOT EXISTS (SELECT 1 FROM container_types t WHERE t.workspace_id = w.id AND t.name = '抽屉');

INSERT INTO container_types (workspace_id, name, description, icon_kind, icon_builtin, sort_order, created_at, updated_at)
SELECT w.id, '架子', '开放式多层置物架', 'builtin', 'Grid', 3, NOW(), NOW()
FROM workspaces w
WHERE NOT EXISTS (SELECT 1 FROM container_types t WHERE t.workspace_id = w.id AND t.name = '架子');

INSERT INTO container_types (workspace_id, name, description, icon_kind, icon_builtin, sort_order, created_at, updated_at)
SELECT w.id, '收纳盒', '小型收纳盒、整理盒', 'builtin', 'Collection', 4, NOW(), NOW()
FROM workspaces w
WHERE NOT EXISTS (SELECT 1 FROM container_types t WHERE t.workspace_id = w.id AND t.name = '收纳盒');

INSERT INTO container_types (workspace_id, name, description, icon_kind, icon_builtin, sort_order, created_at, updated_at)
SELECT w.id, '其他', '未归类的容器', 'builtin', 'CollectionTag', 5, NOW(), NOW()
FROM workspaces w
WHERE NOT EXISTS (SELECT 1 FROM container_types t WHERE t.workspace_id = w.id AND t.name = '其他');

-- +goose Down
DROP TABLE IF EXISTS container_icons;
DROP TABLE IF EXISTS containers;
DROP TABLE IF EXISTS container_types;
