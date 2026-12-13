-- +goose Up
ALTER TABLE sessions ADD COLUMN client TEXT NOT NULL DEFAULT 'web';
ALTER TABLE sessions ADD COLUMN device_name TEXT;

-- +goose Down
ALTER TABLE sessions DROP COLUMN device_name;
ALTER TABLE sessions DROP COLUMN client;
