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
    c.clicked_at DESC,
    c.id DESC
LIMIT
    $3
OFFSET
    $4;

-- name: CountClicksByLinkID :one
-- Bots included, to match GetClicksByLinkID
SELECT
    count(*)
FROM
    click
WHERE
    link_id = $1;

-- =====================================================
-- Analytics: scoped by user and time range, and by link when link_id is set.
-- Bots are excluded unless noted.
-- =====================================================
-- name: GetClickSummary :one
-- Bots are counted apart, in bot_clicks
SELECT
    count(*) FILTER (
        WHERE
            NOT c.is_bot
    ) AS total_clicks,
    count(DISTINCT c.ip_addr) FILTER (
        WHERE
            NOT c.is_bot
    ) AS unique_visitors,
    count(*) FILTER (
        WHERE
            c.is_bot
    ) AS bot_clicks,
    COALESCE(
        min(c.clicked_at) FILTER (
            WHERE
                NOT c.is_bot
        ),
        '0001-01-01 00:00:00+00'::timestamptz
    )::timestamptz AS first_click_at,
    COALESCE(
        max(c.clicked_at) FILTER (
            WHERE
                NOT c.is_bot
        ),
        '0001-01-01 00:00:00+00'::timestamptz
    )::timestamptz AS last_click_at
FROM
    click c
    JOIN link l ON l.id = c.link_id
WHERE
    l.user_id = sqlc.arg ('user_id')
    AND (
        sqlc.narg ('link_id')::bigint IS NULL
        OR l.id = sqlc.narg ('link_id')
    )
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts');

-- name: GetClicksTimeSeries :many
-- bucket: 'hour' | 'day' | 'week' | 'month'
-- shift_seconds moves clicks forward, to lay an earlier period over the current buckets
SELECT
    date_trunc(
        sqlc.arg ('bucket')::text,
        c.clicked_at + make_interval(secs => sqlc.arg ('shift_seconds')::float8),
        sqlc.arg ('time_zone')::text
    )::timestamptz AS bucket,
    count(*) AS clicks,
    count(DISTINCT c.ip_addr) AS unique_visitors
FROM
    click c
    JOIN link l ON l.id = c.link_id
WHERE
    l.user_id = sqlc.arg ('user_id')
    AND (
        sqlc.narg ('link_id')::bigint IS NULL
        OR l.id = sqlc.narg ('link_id')
    )
    AND c.is_bot = false
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts')
GROUP BY
    1
ORDER BY
    1;

-- name: GetClicksTimeSeriesSplit :many
-- dimension: 'source' | 'country' | 'device' | 'browser' | 'os' | 'link' | 'kind'
-- The busiest keys get a series each; the rest come back with is_other set.
-- 'kind' splits people from bots, so it includes bots.
WITH
    scoped AS (
        SELECT
            c.clicked_at,
            (
                CASE sqlc.arg ('dimension')::text
                    WHEN 'source' THEN COALESCE(c.referrer_domain, 'direct')
                    WHEN 'country' THEN COALESCE(c.country_code, 'XX')
                    WHEN 'device' THEN c.device::text
                    WHEN 'browser' THEN COALESCE(c.browser, 'Unknown')
                    WHEN 'os' THEN COALESCE(c.os, 'Unknown')
                    WHEN 'link' THEN l.short_code
                    WHEN 'kind' THEN CASE
                        WHEN c.is_bot THEN 'bot'
                        ELSE 'human'
                    END
                    ELSE ''
                END
            )::text AS key
        FROM
            click c
            JOIN link l ON l.id = c.link_id
        WHERE
            l.user_id = sqlc.arg ('user_id')
            AND (
                sqlc.narg ('link_id')::bigint IS NULL
                OR l.id = sqlc.narg ('link_id')
            )
            AND (
                c.is_bot = false
                OR sqlc.arg ('dimension')::text = 'kind'
            )
            AND c.clicked_at >= sqlc.arg ('from_ts')
            AND c.clicked_at < sqlc.arg ('to_ts')
    ),
    top AS (
        SELECT
            scoped.key,
            count(*) AS clicks
        FROM
            scoped
        GROUP BY
            scoped.key
        ORDER BY
            clicks DESC,
            scoped.key
        LIMIT
            sqlc.arg ('series_limit')
    )
SELECT
    date_trunc(
        sqlc.arg ('bucket')::text,
        s.clicked_at,
        sqlc.arg ('time_zone')::text
    )::timestamptz AS bucket,
    COALESCE(t.key, '')::text AS key,
    (t.key IS NULL)::boolean AS is_other,
    count(*) AS clicks
FROM
    scoped s
    LEFT JOIN top t ON t.key = s.key
GROUP BY
    1,
    2,
    3
ORDER BY
    1;

-- name: GetClicksByHour :many
-- weekday: 1 (Monday) to 7 (Sunday)
SELECT
    extract(
        isodow
        FROM
            c.clicked_at AT TIME ZONE sqlc.arg ('time_zone')::text
    )::int AS weekday,
    extract(
        HOUR
        FROM
            c.clicked_at AT TIME ZONE sqlc.arg ('time_zone')::text
    )::int AS hour,
    count(*) AS clicks
FROM
    click c
    JOIN link l ON l.id = c.link_id
WHERE
    l.user_id = sqlc.arg ('user_id')
    AND (
        sqlc.narg ('link_id')::bigint IS NULL
        OR l.id = sqlc.narg ('link_id')
    )
    AND c.is_bot = false
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts')
GROUP BY
    1,
    2
ORDER BY
    1,
    2;

-- name: GetClickBreakdown :many
-- dimension: 'source' | 'country' | 'device' | 'browser' | 'os'
SELECT
    (
        CASE sqlc.arg ('dimension')::text
            WHEN 'source' THEN COALESCE(c.referrer_domain, 'direct')
            WHEN 'country' THEN COALESCE(c.country_code, 'XX')
            WHEN 'device' THEN c.device::text
            WHEN 'browser' THEN COALESCE(c.browser, 'Unknown')
            WHEN 'os' THEN COALESCE(c.os, 'Unknown')
            ELSE ''
        END
    )::text AS key,
    count(*) AS clicks
FROM
    click c
    JOIN link l ON l.id = c.link_id
WHERE
    l.user_id = sqlc.arg ('user_id')
    AND (
        sqlc.narg ('link_id')::bigint IS NULL
        OR l.id = sqlc.narg ('link_id')
    )
    AND c.is_bot = false
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts')
GROUP BY
    1
ORDER BY
    clicks DESC,
    1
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
    l.user_id = sqlc.arg ('user_id')
    AND (
        sqlc.narg ('link_id')::bigint IS NULL
        OR l.id = sqlc.narg ('link_id')
    )
    AND c.is_bot = false
    AND c.city IS NOT NULL
    AND c.clicked_at >= sqlc.arg ('from_ts')
    AND c.clicked_at < sqlc.arg ('to_ts')
GROUP BY
    c.country_code,
    c.city
ORDER BY
    clicks DESC,
    c.city
LIMIT
    sqlc.arg ('row_limit');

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
