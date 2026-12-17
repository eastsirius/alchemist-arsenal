-- +goose Up
ALTER TABLE llm_settings ADD COLUMN max_context_tokens INTEGER NOT NULL DEFAULT 131072;
ALTER TABLE llm_settings ADD COLUMN max_output_tokens INTEGER NOT NULL DEFAULT 0;
ALTER TABLE llm_settings ADD COLUMN config_template VARCHAR(32) NOT NULL DEFAULT 'custom';

-- +goose Down
ALTER TABLE llm_settings DROP COLUMN config_template;
ALTER TABLE llm_settings DROP COLUMN max_output_tokens;
ALTER TABLE llm_settings DROP COLUMN max_context_tokens;
