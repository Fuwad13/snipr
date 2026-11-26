-- name: CreateUser :one
INSERT INTO
  "user" (id, username, email, password_hash)
VALUES
  ($1, $2, $3, $4)
RETURNING
  id,
  username,
  email,
  created_at,
  updated_at;

-- name: GetUserByID :one
SELECT
  id,
  username,
  email,
  created_at,
  updated_at
FROM
  "user"
WHERE
  id = $1
LIMIT
  1;

-- name: GetUserByEmail :one
SELECT
  id,
  username,
  email,
  created_at,
  updated_at
FROM
  "user"
WHERE
  email = $1
LIMIT
  1;

-- name: GetUserByUsername :one
SELECT
  id,
  username,
  email,
  created_at,
  updated_at
FROM
  "user"
WHERE
  username = $1
LIMIT
  1;

-- name: GetUserForLoginByEmail :one
-- Includes password_hash. Use only in the auth flow.
SELECT
  *
FROM
  "user"
WHERE
  email = $1
LIMIT
  1;

-- name: GetUserForLoginByUsername :one
-- Includes password_hash. Use only in the auth flow.
SELECT
  *
FROM
  "user"
WHERE
  username = $1
LIMIT
  1;

-- name: GetUserPasswordHash :one
-- For "confirm current password" before changing password/email
SELECT
  password_hash
FROM
  "user"
WHERE
  id = $1
LIMIT
  1;

-- name: UpdateUser :one
-- Partial update of profile fields
UPDATE "user"
SET
  username = COALESCE(sqlc.narg ('username'), username),
  email = COALESCE(sqlc.narg ('email'), email),
  updated_at = now()
WHERE
  id = $1
RETURNING
  id,
  username,
  email,
  created_at,
  updated_at;

-- name: UpdateUserPassword :exec
UPDATE "user"
SET
  password_hash = $2,
  updated_at = now()
WHERE
  id = $1;

-- name: DeleteUser :exec
-- Cascades to links, which cascade to clicks
DELETE FROM "user"
WHERE
  id = $1;

-- name: CheckUsernameExists :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      "user"
    WHERE
      username = $1
  );

-- name: CheckEmailExists :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      "user"
    WHERE
      email = $1
  );

-- name: GetUsers :many
-- Admin use
SELECT
  id,
  username,
  email,
  created_at,
  updated_at
FROM
  "user"
ORDER BY
  created_at DESC
LIMIT
  $1
OFFSET
  $2;

-- name: CountUsers :one
SELECT
  count(*)
FROM
  "user";