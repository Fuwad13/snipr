-- +goose Up
CREATE TABLE
  IF NOT EXISTS "user" (
    id uuid PRIMARY KEY DEFAULT (uuidv7 ()),
    username varchar(50) UNIQUE NOT NULL,
    full_name varchar(100) NOT NULL,
    email varchar(255) UNIQUE NOT NULL,
    password_hash varchar(255) NOT NULL,
    created_at timestamptz NOT NULL DEFAULT (now ())
  );

-- +goose Down
DROP TABLE IF EXISTS "user";