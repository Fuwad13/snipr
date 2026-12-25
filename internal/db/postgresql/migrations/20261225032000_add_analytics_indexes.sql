-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS click_link_id_clicked_at_idx ON click (link_id, clicked_at);

CREATE INDEX CONCURRENTLY IF NOT EXISTS link_user_id_idx ON link (user_id);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS link_user_id_idx;

DROP INDEX CONCURRENTLY IF EXISTS click_link_id_clicked_at_idx;
