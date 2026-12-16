-- +goose Up
ALTER TABLE label_templates ADD COLUMN background_kind VARCHAR(16) NOT NULL DEFAULT 'none';
ALTER TABLE label_templates ADD COLUMN background_builtin VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE label_templates ADD COLUMN background_key VARCHAR(255) NOT NULL DEFAULT '';
ALTER TABLE label_templates ADD COLUMN background_mime VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE label_templates ADD COLUMN background_size BIGINT NOT NULL DEFAULT 0;

DELETE FROM label_templates
WHERE created_by = 0 AND name IN ('默认物品标签', '默认容器标签');

INSERT INTO label_templates
    (workspace_id, kind, name, paper_size, orientation, schema_version, elements, background_kind, background_builtin, background_key, background_mime, background_size, created_by, created_at, updated_at)
SELECT
    w.id,
    'item',
    '羊皮卷 · 物品标签',
    'deli_q1a',
    'landscape',
    1,
    '[{"id":"qr-1","type":"qrcode","x":8,"y":10,"size":76},{"id":"name-1","type":"text","variable":"item.class_name","x":92,"y":8,"width":124,"height":36,"align":"left","font_size":22,"bold":true},{"id":"desc-1","type":"text","variable":"item.class_description","x":92,"y":48,"width":124,"height":40,"align":"left","font_size":13}]',
    'builtin',
    'parchment-scroll',
    '',
    '',
    0,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
FROM workspaces w
WHERE NOT EXISTS (
    SELECT 1 FROM label_templates t
    WHERE t.workspace_id = w.id AND t.kind = 'item' AND t.name = '羊皮卷 · 物品标签'
);

INSERT INTO label_templates
    (workspace_id, kind, name, paper_size, orientation, schema_version, elements, background_kind, background_builtin, background_key, background_mime, background_size, created_by, created_at, updated_at)
SELECT
    w.id,
    'container',
    '羊皮卷 · 容器标签',
    'deli_q1a',
    'landscape',
    1,
    '[{"id":"qr-1","type":"qrcode","x":8,"y":10,"size":76},{"id":"name-1","type":"text","variable":"container.name","x":92,"y":8,"width":124,"height":36,"align":"left","font_size":22,"bold":true},{"id":"desc-1","type":"text","variable":"container.description","x":92,"y":48,"width":124,"height":40,"align":"left","font_size":13}]',
    'builtin',
    'parchment-scroll',
    '',
    '',
    0,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
FROM workspaces w
WHERE NOT EXISTS (
    SELECT 1 FROM label_templates t
    WHERE t.workspace_id = w.id AND t.kind = 'container' AND t.name = '羊皮卷 · 容器标签'
);

INSERT INTO label_templates
    (workspace_id, kind, name, paper_size, orientation, schema_version, elements, background_kind, background_builtin, background_key, background_mime, background_size, created_by, created_at, updated_at)
SELECT
    w.id,
    'item',
    '星盘印记 · 物品标签',
    'deli_q1a',
    'landscape',
    1,
    '[{"id":"qr-1","type":"qrcode","x":8,"y":10,"size":76},{"id":"name-1","type":"text","variable":"item.class_name","x":92,"y":8,"width":124,"height":36,"align":"left","font_size":22,"bold":true},{"id":"desc-1","type":"text","variable":"item.class_description","x":92,"y":48,"width":124,"height":40,"align":"left","font_size":13}]',
    'builtin',
    'astrolabe-seal',
    '',
    '',
    0,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
FROM workspaces w
WHERE NOT EXISTS (
    SELECT 1 FROM label_templates t
    WHERE t.workspace_id = w.id AND t.kind = 'item' AND t.name = '星盘印记 · 物品标签'
);

INSERT INTO label_templates
    (workspace_id, kind, name, paper_size, orientation, schema_version, elements, background_kind, background_builtin, background_key, background_mime, background_size, created_by, created_at, updated_at)
SELECT
    w.id,
    'container',
    '星盘印记 · 容器标签',
    'deli_q1a',
    'landscape',
    1,
    '[{"id":"qr-1","type":"qrcode","x":8,"y":10,"size":76},{"id":"name-1","type":"text","variable":"container.name","x":92,"y":8,"width":124,"height":36,"align":"left","font_size":22,"bold":true},{"id":"desc-1","type":"text","variable":"container.description","x":92,"y":48,"width":124,"height":40,"align":"left","font_size":13}]',
    'builtin',
    'astrolabe-seal',
    '',
    '',
    0,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
FROM workspaces w
WHERE NOT EXISTS (
    SELECT 1 FROM label_templates t
    WHERE t.workspace_id = w.id AND t.kind = 'container' AND t.name = '星盘印记 · 容器标签'
);

INSERT INTO label_templates
    (workspace_id, kind, name, paper_size, orientation, schema_version, elements, background_kind, background_builtin, background_key, background_mime, background_size, created_by, created_at, updated_at)
SELECT
    w.id,
    'item',
    '档案索引 · 物品标签',
    'deli_q1a',
    'landscape',
    1,
    '[{"id":"qr-1","type":"qrcode","x":8,"y":10,"size":76},{"id":"name-1","type":"text","variable":"item.class_name","x":92,"y":8,"width":124,"height":36,"align":"left","font_size":22,"bold":true},{"id":"desc-1","type":"text","variable":"item.class_description","x":92,"y":48,"width":124,"height":40,"align":"left","font_size":13}]',
    'builtin',
    'archive-index',
    '',
    '',
    0,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
FROM workspaces w
WHERE NOT EXISTS (
    SELECT 1 FROM label_templates t
    WHERE t.workspace_id = w.id AND t.kind = 'item' AND t.name = '档案索引 · 物品标签'
);

INSERT INTO label_templates
    (workspace_id, kind, name, paper_size, orientation, schema_version, elements, background_kind, background_builtin, background_key, background_mime, background_size, created_by, created_at, updated_at)
SELECT
    w.id,
    'container',
    '档案索引 · 容器标签',
    'deli_q1a',
    'landscape',
    1,
    '[{"id":"qr-1","type":"qrcode","x":8,"y":10,"size":76},{"id":"name-1","type":"text","variable":"container.name","x":92,"y":8,"width":124,"height":36,"align":"left","font_size":22,"bold":true},{"id":"desc-1","type":"text","variable":"container.description","x":92,"y":48,"width":124,"height":40,"align":"left","font_size":13}]',
    'builtin',
    'archive-index',
    '',
    '',
    0,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
FROM workspaces w
WHERE NOT EXISTS (
    SELECT 1 FROM label_templates t
    WHERE t.workspace_id = w.id AND t.kind = 'container' AND t.name = '档案索引 · 容器标签'
);

INSERT INTO label_templates
    (workspace_id, kind, name, paper_size, orientation, schema_version, elements, background_kind, background_builtin, background_key, background_mime, background_size, created_by, created_at, updated_at)
SELECT
    w.id,
    'item',
    '简约 · 物品标签',
    'deli_q1a',
    'portrait',
    1,
    '[{"id":"qr-1","type":"qrcode","x":12,"y":8,"size":72},{"id":"name-1","type":"text","variable":"item.class_name","x":4,"y":88,"width":88,"height":48,"align":"center","font_size":18,"bold":true},{"id":"desc-1","type":"text","variable":"item.class_description","x":4,"y":142,"width":88,"height":60,"align":"center","font_size":12}]',
    'none',
    '',
    '',
    '',
    0,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
FROM workspaces w
WHERE NOT EXISTS (
    SELECT 1 FROM label_templates t
    WHERE t.workspace_id = w.id AND t.kind = 'item' AND t.name = '简约 · 物品标签'
);

INSERT INTO label_templates
    (workspace_id, kind, name, paper_size, orientation, schema_version, elements, background_kind, background_builtin, background_key, background_mime, background_size, created_by, created_at, updated_at)
SELECT
    w.id,
    'container',
    '简约 · 容器标签',
    'deli_q1a',
    'portrait',
    1,
    '[{"id":"qr-1","type":"qrcode","x":12,"y":8,"size":72},{"id":"name-1","type":"text","variable":"container.name","x":4,"y":88,"width":88,"height":48,"align":"center","font_size":18,"bold":true},{"id":"desc-1","type":"text","variable":"container.description","x":4,"y":142,"width":88,"height":60,"align":"center","font_size":12}]',
    'none',
    '',
    '',
    '',
    0,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
FROM workspaces w
WHERE NOT EXISTS (
    SELECT 1 FROM label_templates t
    WHERE t.workspace_id = w.id AND t.kind = 'container' AND t.name = '简约 · 容器标签'
);

-- +goose Down
DELETE FROM label_templates WHERE created_by = 0 AND name IN ('默认物品标签', '默认容器标签', '羊皮卷 · 物品标签', '星盘印记 · 物品标签', '档案索引 · 物品标签', '羊皮卷 · 容器标签', '星盘印记 · 容器标签', '档案索引 · 容器标签', '简约 · 物品标签', '简约 · 容器标签');
ALTER TABLE label_templates DROP COLUMN background_size;
ALTER TABLE label_templates DROP COLUMN background_mime;
ALTER TABLE label_templates DROP COLUMN background_key;
ALTER TABLE label_templates DROP COLUMN background_builtin;
ALTER TABLE label_templates DROP COLUMN background_kind;
