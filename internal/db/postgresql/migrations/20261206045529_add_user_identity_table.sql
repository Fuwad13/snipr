-- +goose Up
CREATE TABLE IF NOT EXISTS user_identity (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES "user" (id) ON DELETE CASCADE,
    provider varchar(50) NOT NULL CHECK (provider IN ('google')),
    provider_user_id varchar(255) NOT NULL,
    provider_email varchar(255),
    created_at timestamptz NOT NULL DEFAULT (now()),
    UNIQUE (provider, provider_user_id),
    UNIQUE (user_id, provider)
);

-- +goose Down
DROP TABLE IF EXISTS user_identity;
