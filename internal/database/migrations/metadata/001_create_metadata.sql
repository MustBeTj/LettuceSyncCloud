-- +goose Up
CREATE TABLE ls_media (
    id INTEGER PRIMARY KEY,
    tvdb_id INTEGER NOT NULL,
    imdb_id TEXT UNIQUE,
    type TEXT NOT NULL,
    name TEXT NOT NULL,
    year TEXT,
    series_id INTEGER REFERENCES ls_media(id) ON DELETE CASCADE,
    season INTEGER,
    episode INTEGER,
    metadata TEXT NOT NULL,

    UNIQUE (tvdb_id, type)
);

CREATE INDEX idx_media_series_id ON ls_media (series_id);

CREATE TABLE ls_media_relations (
    media_id INTEGER NOT NULL REFERENCES ls_media(id) ON DELETE CASCADE,
    relation_type TEXT NOT NULL,
    related_id INTEGER NOT NULL,

    PRIMARY KEY (media_id, relation_type, related_id)
);

CREATE TABLE ls_images (
    id INTEGER PRIMARY KEY,
    tvdb_id INTEGER NOT NULL UNIQUE,
    path TEXT NOT NULL
);

CREATE TABLE ls_people (
    id INTEGER PRIMARY KEY,
    tvdb_id INTEGER NOT NULL UNIQUE,
    imdb_id TEXT,
    name TEXT NOT NULL,
    image_id INTEGER REFERENCES ls_images(id) ON DELETE SET NULL
);

CREATE TABLE ls_genres (
    id INTEGER PRIMARY KEY,
    tvdb_id INTEGER NOT NULL UNIQUE,
    value TEXT NOT NULL,
    label TEXT NOT NULL
);

CREATE TABLE ls_tag_types (
    id INTEGER PRIMARY KEY,
    tvdb_id INTEGER NOT NULL UNIQUE,
    value TEXT NOT NULL,
    label TEXT NOT NULL
);

CREATE TABLE ls_tags (
    id INTEGER PRIMARY KEY,
    tvdb_id INTEGER NOT NULL UNIQUE,
    type_id INTEGER REFERENCES ls_tag_types(id) ON DELETE SET NULL,
    value TEXT NOT NULL,
    label TEXT NOT NULL
);

CREATE TABLE ls_ratings (
    id INTEGER PRIMARY KEY,
    tvdb_id INTEGER NOT NULL UNIQUE,
    value TEXT NOT NULL,
    label TEXT NOT NULL,
    country TEXT NOT NULL,
    description TEXT
);

CREATE INDEX idx_media_relations_lookup
    ON ls_media_relations (relation_type, related_id, media_id);

-- +goose Down
DROP TABLE ls_media_relations;
DROP TABLE ls_people;
DROP TABLE ls_images;
DROP TABLE ls_ratings;
DROP TABLE ls_tags;
DROP TABLE ls_tag_types;
DROP TABLE ls_genres;
DROP TABLE ls_media;