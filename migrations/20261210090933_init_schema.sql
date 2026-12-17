-- +goose Up

CREATE TABLE users
(
    id               BIGSERIAL PRIMARY KEY,
    email            TEXT        NOT NULL UNIQUE,
    password_hash    TEXT        NOT NULL,
    telegram_chat_id BIGINT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE subscriptions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sport TEXT NOT NULL,
    min_edge_percent NUMERIC(5,2) NOT NULL,
    min_odds NUMERIC(6,2) NOT NULL,
    max_odds NUMERIC(6,2) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE anomalies (
  id BIGSERIAL PRIMARY KEY,
  match_id TEXT NOT NULL,
  sport TEXT NOT NULL,
  bookmaker TEXT NOT NULL,
  outcome TEXT NOT NULL,
  odds NUMERIC(6, 2) NOT NULL,
  fair_odds NUMERIC(6, 2) NOT NULL,
  edge_percent NUMERIC(5,2) NOT NULL,
  detected_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_subscriptions_user_id ON subscriptions(user_id);
CREATE INDEX idx_anomalies_sport_detected_at ON anomalies(sport, detected_at DESC);

-- +goose Down

DROP TABLE IF EXISTS anomalies;
DROP TABLE IF EXISTS subscriptions;
DROP TABLE IF EXISTS users;
