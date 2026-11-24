-- name: GetUsers :many
SELECT
  *
FROM
  "user";

-- name: GetUserByID :one
SELECT 
  *
FROM
  "user"
WHERE
  id = $1;

-- name: GetUserByEmail :one
SELECT
  *
FROM
  "user"
WHERE
  email = $1;

-- name: CreateUser :one
INSERT INTO
  "user" (username, email, password_hash)
VALUES
  ($1, $2, $3)
RETURNING
  *;
