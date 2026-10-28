-- +goose Up
CREATE TABLE search_cache (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    provider VARCHAR(10) NOT NULL,
    type VARCHAR(10) NOT NULL,
    name VARCHAR(50),
    year INTEGER,
    season INTEGER,
    episode INTEGER
);

-- +goose Down
DROP TABLE search_cache;