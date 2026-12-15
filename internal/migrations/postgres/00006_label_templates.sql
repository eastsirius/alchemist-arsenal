-- +goose Up
CREATE TABLE IF NOT EXISTS label_templates (
    id             BIGSERIAL PRIMARY KEY,
    workspace_id   BIGINT        NOT NULL,
    kind           VARCHAR(16)   NOT NULL,
    name           VARCHAR(64)   NOT NULL,
    paper_size     VARCHAR(32)   NOT NULL,
    orientation    VARCHAR(16)   NOT NULL,
    schema_version INTEGER       NOT NULL DEFAULT 1,
    elements       TEXT          NOT NULL,
    created_by     BIGINT        NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ   NOT NULL,
    updated_at     TIMESTAMPTZ   NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_label_templates_ws_kind_name ON label_templates (workspace_id, kind, name);
CREATE INDEX IF NOT EXISTS idx_label_templates_ws_kind ON label_templates (workspace_id, kind, id);

INSERT INTO label_templates
    (workspace_id, kind, name, paper_size, orientation, schema_version, elements, created_by, created_at, updated_at)
SELECT
    w.id,
    'item',
    '默认物品标签',
    'deli_q1a',
    'portrait',
    1,
    '[{"id":"qr-1","type":"qrcode","x":18,"y":10,"size":60},{"id":"name-1","type":"text","variable":"item.class_name","x":4,"y":78,"width":88,"height":34,"align":"center","font_size":12,"bold":true},{"id":"remark-1","type":"text","variable":"item.remark","x":4,"y":116,"width":88,"height":26,"align":"center","font_size":9},{"id":"container-1","type":"text","variable":"item.container_path","x":4,"y":146,"width":88,"height":24,"align":"center","font_size":8},{"id":"uid-1","type":"text","variable":"item.uid_short","x":4,"y":212,"width":88,"height":14,"align":"center","font_size":7}]',
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
FROM workspaces w
WHERE NOT EXISTS (
    SELECT 1 FROM label_templates t
    WHERE t.workspace_id = w.id AND t.kind = 'item'
);

INSERT INTO label_templates
    (workspace_id, kind, name, paper_size, orientation, schema_version, elements, created_by, created_at, updated_at)
SELECT
    w.id,
    'container',
    '默认容器标签',
    'deli_q1a',
    'portrait',
    1,
    '[{"id":"qr-1","type":"qrcode","x":18,"y":10,"size":60},{"id":"name-1","type":"text","variable":"container.name","x":4,"y":78,"width":88,"height":34,"align":"center","font_size":12,"bold":true},{"id":"type-1","type":"text","variable":"container.type_name","x":4,"y":118,"width":88,"height":22,"align":"center","font_size":9},{"id":"path-1","type":"text","variable":"container.path","x":4,"y":146,"width":88,"height":44,"align":"center","font_size":8}]',
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
FROM workspaces w
WHERE NOT EXISTS (
    SELECT 1 FROM label_templates t
    WHERE t.workspace_id = w.id AND t.kind = 'container'
);

-- +goose Down
DROP TABLE IF EXISTS label_templates;
