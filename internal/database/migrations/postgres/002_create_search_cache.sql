-- +goose Up
CREATE TABLE search_cache (
    id INTEGER PRIMARY KEY,
    query TEXT NOT NULL
);

-- +goose Down
DROP TABLE search_cache;