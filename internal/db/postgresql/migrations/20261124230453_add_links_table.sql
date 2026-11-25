-- +goose Up
CREATE TABLE IF NOT EXISTS link (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    short_code varchar(50) UNIQUE NOT NULL,
    original_url text NOT NULL,
    user_id uuid REFERENCES "user" (id) ON DELETE CASCADE,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT (now()),
    updated_at timestamptz NOT NULL DEFAULT (now())
);

-- +goose Down
DROP TABLE IF EXISTS link;