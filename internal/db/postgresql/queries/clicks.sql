-- =====================================================
-- Writes
-- =====================================================
-- name: CreateClick :one
INSERT INTO
    click (
        link_id,
        ip_addr,
        user_agent,
        referrer,
        referrer_domain,
        country_code,
        region,
        city,
        device,
        browser,
        os,
        is_bot
    )
VALUES
    ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING
    *;

-- name: CreateClicksBatch :copyfrom
-- Bulk insert (pgx/v5 only). Useful if you buffer clicks and flush in batches.
INSERT INTO
    click (
        link_id,
        clicked_at,
        ip_addr,
        user_agent,
        referrer,
        referrer_domain,
        country_code,
        region,
        city,
        device,
        browser,
        os,
        is_bot
    )
VALUES
    (
        $1,
        $2,
        $3,
        $4,
        $5,
        $6,
        $7,
        $8,
        $9,
        $10,
        $11,
        $12,
        $13
    );

-- name: DeleteClicksOlderThan :execrows
-- Retention cleanup job
DELETE FROM click
WHERE
    clicked_at < $1;

-- name: DeleteClicksByLinkID :exec
DELETE FROM click
WHERE
    link_id = $1;

-- =====================================================
-- Reads (raw clicks)
-- =====================================================
-- name: GetClickByID :one
SELECT
    *
FROM
    click
WHERE
    id = $1
LIMIT
    1;

-- name: GetClicksByLinkID :many
-- Ownership-checked, paginated raw click log
SELECT
    c.*
FROM
    click c
    JOIN link l ON l.id = c.link_id
WHERE
    c.link_id = $1
    AND l.user_id = $2
ORDER BY
    c.clicked_at DESC
LIMIT
    $3
OFFSET
    $4;

-- name: CountClicksByLinkID :one
SELECT
    count(*)
FROM
    click
WHERE
    link_id = $1
    AND is_bot = false;

-- =====================================================
-- Analytics (all scoped by link + time range, bots excluded)
-- =====================================================
-- name: GetLinkClickSummary :one
SELECT
    count(*) AS total_clicks,
    count(DISTINCT c.ip_addr) AS unique_visitors,
    COALESCE(min(c.clicked_at), '0001-01-01 00:00:00+00'::timestamptz)::timestamptz AS first_click_at,
    COALESCE(max(c.clicked_at), '0001-01-01 00:00:00+00'::timestamptz)::timestamptz AS last_click_at
FROM
    click c
    JOIN link l ON l.id = c.link_id
WHERE
    c.link_id = $1
    AND l.user_id = $2
    AND c.is_bot = false
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts');

-- name: GetClicksTimeSeries :many
-- bucket: 'hour' | 'day' | 'week' | 'month'
SELECT
    date_trunc(sqlc.arg ('bucket')::text, c.clicked_at)::timestamptz AS bucket,
    count(*) AS clicks,
    count(DISTINCT c.ip_addr) AS unique_visitors
FROM
    click c
    JOIN link l ON l.id = c.link_id
WHERE
    c.link_id = $1
    AND l.user_id = $2
    AND c.is_bot = false
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts')
GROUP BY
    1
ORDER BY
    1;

-- name: GetTopReferrers :many
SELECT
    COALESCE(c.referrer_domain, 'direct') AS referrer_domain,
    count(*) AS clicks
FROM
    click c
    JOIN link l ON l.id = c.link_id
WHERE
    c.link_id = $1
    AND l.user_id = $2
    AND c.is_bot = false
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts')
GROUP BY
    1
ORDER BY
    clicks DESC
LIMIT
    sqlc.arg ('row_limit');

-- name: GetTopCountries :many
SELECT
    COALESCE(c.country_code, 'XX')::char(2) AS country_code,
    count(*) AS clicks
FROM
    click c
    JOIN link l ON l.id = c.link_id
WHERE
    c.link_id = $1
    AND l.user_id = $2
    AND c.is_bot = false
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts')
GROUP BY
    1
ORDER BY
    clicks DESC
LIMIT
    sqlc.arg ('row_limit');

-- name: GetTopCities :many
SELECT
    c.country_code,
    c.city,
    count(*) AS clicks
FROM
    click c
    JOIN link l ON l.id = c.link_id
WHERE
    c.link_id = $1
    AND l.user_id = $2
    AND c.is_bot = false
    AND c.city IS NOT NULL
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts')
GROUP BY
    c.country_code,
    c.city
ORDER BY
    clicks DESC
LIMIT
    sqlc.arg ('row_limit');

-- name: GetDeviceBreakdown :many
SELECT
    c.device,
    count(*) AS clicks
FROM
    click c
    JOIN link l ON l.id = c.link_id
WHERE
    c.link_id = $1
    AND l.user_id = $2
    AND c.is_bot = false
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts')
GROUP BY
    c.device
ORDER BY
    clicks DESC;

-- name: GetBrowserBreakdown :many
SELECT
    COALESCE(c.browser, 'Unknown') AS browser,
    count(*) AS clicks
FROM
    click c
    JOIN link l ON l.id = c.link_id
WHERE
    c.link_id = $1
    AND l.user_id = $2
    AND c.is_bot = false
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts')
GROUP BY
    1
ORDER BY
    clicks DESC
LIMIT
    sqlc.arg ('row_limit');

-- name: GetOSBreakdown :many
SELECT
    COALESCE(c.os, 'Unknown') AS os,
    count(*) AS clicks
FROM
    click c
    JOIN link l ON l.id = c.link_id
WHERE
    c.link_id = $1
    AND l.user_id = $2
    AND c.is_bot = false
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts')
GROUP BY
    1
ORDER BY
    clicks DESC
LIMIT
    sqlc.arg ('row_limit');

-- name: GetBotClickCount :one
SELECT
    count(*) FILTER (
        WHERE
            c.is_bot
    ) AS bot_clicks,
    count(*) FILTER (
        WHERE
            NOT c.is_bot
    ) AS human_clicks
FROM
    click c
    JOIN link l ON l.id = c.link_id
WHERE
    c.link_id = $1
    AND l.user_id = $2
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts');

-- =====================================================
-- User-level (dashboard) analytics
-- =====================================================
-- name: GetUserClickSummary :one
SELECT
    count(*) AS total_clicks,
    count(DISTINCT c.ip_addr) AS unique_visitors
FROM
    click c
    JOIN link l ON l.id = c.link_id
WHERE
    l.user_id = $1
    AND c.is_bot = false
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts');

-- name: GetUserClicksTimeSeries :many
SELECT
    date_trunc(sqlc.arg ('bucket')::text, c.clicked_at)::timestamptz AS bucket,
    count(*) AS clicks
FROM
    click c
    JOIN link l ON l.id = c.link_id
WHERE
    l.user_id = $1
    AND c.is_bot = false
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts')
GROUP BY
    1
ORDER BY
    1;

-- name: GetUserTopLinks :many
SELECT
    l.id,
    l.short_code,
    l.original_url,
    count(c.id) AS clicks
FROM
    link l
    JOIN click c ON c.link_id = l.id
WHERE
    l.user_id = $1
    AND c.is_bot = false
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts')
GROUP BY
    l.id
ORDER BY
    clicks DESC
LIMIT
    sqlc.arg ('row_limit');