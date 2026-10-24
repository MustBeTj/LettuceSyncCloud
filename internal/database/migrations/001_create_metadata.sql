-- +goose Up
CREATE TABLE IF NOT EXISTS media (
    id INTEGER PRIMARY KEY,
    imdbid TEXT NOT NULL,
    type TEXT NOT NULL,
    name TEXT,
    year INTEGER,
    season INTEGER,
    episode INTEGER,
    metadata TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS people (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    image TEXT NOT NULL
);

-- +goose Down
DROP TABLE people;
DROP TABLE media;
