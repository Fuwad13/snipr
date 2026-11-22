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

-- name: CreateUser :one
INSERT INTO
  "user" (username, full_name, email, password_hash)
VALUES
  ($1, $2, $3, $4)
RETURNING
  *;
