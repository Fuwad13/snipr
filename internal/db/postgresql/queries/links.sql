-- =====================================================
-- Writes
-- =====================================================
-- name: CreateLink :one
-- user_id is optional: pass NULL for anonymous link creation
INSERT INTO
    link (short_code, original_url, user_id)
VALUES
    (
        $1,
        $2,
        sqlc.narg ('user_id')
    )
RETURNING
    *;

-- name: UpdateLink :one
-- Updates destination URL or active status, ensuring the user owns the link
UPDATE link
SET
    original_url = COALESCE(sqlc.narg ('original_url'), original_url),
    is_active = COALESCE(sqlc.narg ('is_active'), is_active),
    updated_at = now()
WHERE
    id = $1
    AND user_id = $2
RETURNING
    *;

-- name: SetLinkActiveStatus :one
-- Ownership-checked toggle
UPDATE link
SET
    is_active = $3,
    updated_at = now()
WHERE
    id = $1
    AND user_id = $2
RETURNING
    *;

-- name: DeleteLink :one
-- Returns the deleted link's short code (for cache invalidation).
-- No row means not found or not owned by this user.
DELETE FROM link
WHERE
    id = $1
    AND user_id = $2
RETURNING
    short_code;

-- =====================================================
-- Redirect hot path
-- =====================================================
-- name: GetRedirectTargetByShortCode :one
-- Minimal columns for the redirect endpoint. Inactive links aren't resolved.
SELECT
    id,
    original_url
FROM
    link
WHERE
    short_code = $1
    AND is_active = true
LIMIT
    1;

-- name: GetActiveLinkByShortCode :one
SELECT
    *
FROM
    link
WHERE
    short_code = $1
    AND is_active = true
LIMIT
    1;

-- name: GetLinkByShortCode :one
-- Includes inactive links
SELECT
    *
FROM
    link
WHERE
    short_code = $1
LIMIT
    1;

-- name: CheckShortCodeExists :one
SELECT
    EXISTS (
        SELECT
            1
        FROM
            link
        WHERE
            short_code = $1
    );

-- =====================================================
-- Reads (dashboard / management)
-- =====================================================
-- name: GetLinkByID :one
-- Not ownership-checked. Internal use only (workers, admin).
SELECT
    *
FROM
    link
WHERE
    id = $1
LIMIT
    1;

-- name: GetLinkByIDAndUserID :one
-- Ownership-checked. Use this in user-facing handlers.
SELECT
    *
FROM
    link
WHERE
    id = $1
    AND user_id = $2
LIMIT
    1;

-- name: GetLinksByUserID :many
-- Optional filters: pass NULL to skip.
--   search    -> substring match on short_code or original_url
--   is_active -> filter by status
SELECT
    *
FROM
    link
WHERE
    user_id = $1
    AND (
        sqlc.narg ('is_active')::boolean IS NULL
        OR is_active = sqlc.narg ('is_active')
    )
    AND (
        sqlc.narg ('search')::text IS NULL
        OR short_code ILIKE '%' || sqlc.narg ('search')::text || '%'
        OR original_url ILIKE '%' || sqlc.narg ('search')::text || '%'
    )
ORDER BY
    created_at DESC
LIMIT
    sqlc.arg ('row_limit')
OFFSET
    sqlc.arg ('row_offset');

-- name: CountLinksByUserID :one
-- Same filters as GetLinksByUserID so pagination totals match
SELECT
    count(*)
FROM
    link
WHERE
    user_id = $1
    AND (
        sqlc.narg ('is_active')::boolean IS NULL
        OR is_active = sqlc.narg ('is_active')
    )
    AND (
        sqlc.narg ('search')::text IS NULL
        OR short_code ILIKE '%' || sqlc.narg ('search')::text || '%'
        OR original_url ILIKE '%' || sqlc.narg ('search')::text || '%'
    );

-- name: GetLinksWithClickCountsByUserID :many
-- Dashboard list with all-time human click counts per link.
-- Same filters as GetLinksByUserID so it pairs with CountLinksByUserID.
SELECT
    l.*,
    (
        SELECT
            count(*)
        FROM
            click c
        WHERE
            c.link_id = l.id
            AND c.is_bot = false
    ) AS total_clicks
FROM
    link l
WHERE
    l.user_id = $1
    AND (
        sqlc.narg ('is_active')::boolean IS NULL
        OR l.is_active = sqlc.narg ('is_active')
    )
    AND (
        sqlc.narg ('search')::text IS NULL
        OR l.short_code ILIKE '%' || sqlc.narg ('search')::text || '%'
        OR l.original_url ILIKE '%' || sqlc.narg ('search')::text || '%'
    )
ORDER BY
    l.created_at DESC
LIMIT
    sqlc.arg ('row_limit')
OFFSET
    sqlc.arg ('row_offset');