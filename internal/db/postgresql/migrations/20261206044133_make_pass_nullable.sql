-- +goose Up
ALTER TABLE "user"
ALTER COLUMN password_hash
DROP NOT NULL;

-- +goose Down
ALTER TABLE "user"
ALTER COLUMN password_hash
SET NOT NULL;