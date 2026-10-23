-- +goose Up
CREATE TABLE metadata (
    id INTEGER PRIMARY KEY,
    media_id int64 NOT NULL,
    media_type TEXT NOT NULL,
    identity TEXT NOT NULL,
    metadata TEXT NOT NULL
);

-- +goose Down
DROP TABLE metadata;