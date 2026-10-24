package models

import (
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/cdb"
)

// ---------------------------------------------------------------------------------------------------------------------

type MediaType string

const (
	MediaTypeMovie MediaType = "movie"
	MediaTypeTV    MediaType = "tv"
)

type MediaStatus string

const (
	MediaStatusReleased MediaStatus = "released"
)

type CastType string

const (
	CastTypeActor    CastType = "actor"
	CastTypeDirector CastType = "director"
	CastTypeProducer CastType = "producer"
	CastTypeWriter   CastType = "writer"
)

// ---------------------------------------------------------------------------------------------------------------------

type Media struct {
	ID       int64         `json:"id"`
	ImdbID   string        `json:"imdbId"`
	Type     MediaType     `json:"type"`
	Name     *string       `json:"name"`
	Year     *int          `json:"year"`
	Season   *int          `json:"season,omitempty"`
	Episode  *int          `json:"episode,omitempty"`
	Metadata MediaMetadata `json:"metadata"`
}

func (m *Media) SetID(id int64) {
	m.ID = id
}

type MediaMetadata struct {
	Name    *string      `json:"name"`
	Slug    *string      `json:"slug"`
	Image   *string      `json:"image"`
	Status  *MediaStatus `json:"status"`
	Genres  []string     `json:"genres"`
	Artwork []string     `json:"artwork"`

	Trailers []struct {
		Name     string `json:"name"`
		URL      string `json:"url"`
		Duration int    `json:"duration"`
	} `json:"trailers"`

	Rating struct {
		RottenTomatoes int `json:"rottenTomatoes"`
		IMDB           int `json:"imdb"`
		TMDB           int `json:"tmdb"`
	} `json:"rating"`

	Cast []struct {
		Type          CastType `json:"type"`
		CharacterName *string  `json:"characterName,omitempty"`
		Person        *Person  `json:"person"`
	} `json:"cast"`

	ContentRating []struct {
		Name        string `json:"name"`
		Country     string `json:"country"`
		Description string `json:"description"`
	} `json:"contentRating"`
}

func (m *MediaMetadata) Scan(value any) error {
	return cdb.Scan(value, m)
}
