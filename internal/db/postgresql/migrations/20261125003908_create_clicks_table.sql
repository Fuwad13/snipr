-- +goose Up
CREATE TYPE device_type AS ENUM('desktop', 'mobile', 'tablet', 'bot', 'unknown');

CREATE TABLE IF NOT EXISTS click (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    link_id bigint NOT NULL REFERENCES link (id) ON DELETE CASCADE,
    clicked_at timestamptz NOT NULL DEFAULT (now()),
    ip_addr varchar(64),
    user_agent text,
    referrer text,
    referrer_domain varchar(255),
    country_code char(2),
    region varchar(100),
    city varchar(100),
    device device_type NOT NULL DEFAULT 'unknown',
    browser varchar(50),
    os varchar(50),
    is_bot boolean NOT NULL DEFAULT false
);

-- +goose Down
DROP TABLE IF EXISTS click;

DROP TYPE IF EXISTS device_type;
