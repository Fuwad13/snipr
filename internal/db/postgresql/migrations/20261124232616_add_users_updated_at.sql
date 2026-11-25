-- +goose Up
ALTER TABLE "user"
ADD COLUMN updated_at timestamptz NOT NULL DEFAULT (now());

-- +goose Down
ALTER TABLE "user"
DROP COLUMN updated_at;