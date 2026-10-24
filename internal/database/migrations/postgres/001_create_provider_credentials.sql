-- +goose Up
CREATE TABLE IF NOT EXISTS provider_credentials (
    provider TEXT PRIMARY KEY,
    api_key TEXT NOT NULL,
    access_token TEXT,
    token_issued_at TIMESTAMPTZ
);

-- +goose Down
DROP TABLE provider_credentials;