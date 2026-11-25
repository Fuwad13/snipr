-- +goose Up
ALTER TABLE "user"
DROP COLUMN full_name;

-- +goose Down
ALTER TABLE "user"
ADD COLUMN full_name VARCHAR(100) NOT NULL;
