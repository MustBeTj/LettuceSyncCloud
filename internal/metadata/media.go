package metadata

import (
	"strconv"
	"time"

	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/metadata/providers/tvdb"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/cdb"
)

// ---------------------------------------------------------------------------------------------------------------------

type MediaType string

const (
	MediaTypeMovie  MediaType = "movie"
	MediaTypeSeries MediaType = "series"
)

type MediaStatus string

const (
	MediaStatusReleased MediaStatus = "released"
	MediaStatusEnded    MediaStatus = "ended"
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
	Name     string        `json:"name"`
	Year     *int          `json:"year"`
	Season   *int          `json:"season,omitempty"`
	Episode  *int          `json:"episode,omitempty"`
	Metadata MediaMetadata `json:"metadata"`
}

func (m *Media) MapRow(row cdb.RowScanner) error {
	if err := cdb.MapRow(
		row,
		&m.ID,
		&m.ImdbID,
		&m.Type,
		&m.Name,
		&m.Year,
		&m.Season,
		&m.Episode,
		&m.Metadata,
	); err != nil {
		return err
	}

	return nil
}

// ---------------------------------------------------------------------------------------------------------------------

type MediaMetadata struct {
	Name       *string      `json:"name"`
	Year       int          `json:"year"`
	FirstAired string       `json:"firstAired"`
	LastAired  string       `json:"lastAired"`
	Slug       *string      `json:"slug"`
	Image      *string      `json:"image"`
	Status     *MediaStatus `json:"status"`
	Genres     []string     `json:"genres"`
	Artwork    []string     `json:"artwork"`
	Overview   string       `json:"overview"`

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

// ---------------------------------------------------------------------------------------------------------------------

type Person struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Image *string `json:"image"`
}

// ---------------------------------------------------------------------------------------------------------------------

func NewMediaFromTVDBEntry(mediaType MediaType, entry tvdb.BasicMovieData) (*Media, error) {
	//lg := clog.NewContextEmpty()

	media := Media{
		Type: mediaType,
		Name: entry.Name,
	}

	// media.ImdbID
	for _, source := range entry.RemoteIDs {
		if source.SourceName == "IMDB" {
			media.ImdbID = source.ID
		}
	}

	// media.Year
	if entry.Year != "" || entry.FirstAirTime != "" {
		year, err := strconv.Atoi(entry.Year)

		if err != nil {
			entryDate, err := time.Parse("2006-01-02", entry.FirstAirTime)
			if err == nil {
				year = entryDate.Year()
			}
		}

		if year > 0 {
			media.Year = &year
		}
	}

	// todo: media.Season
	// todo: media.Episode

	// media.Metadata
	//metadata, err := NewMetadataFromTVDBEntry(entry)
	//
	//if err != nil {
	//	return nil, lg.Err("could not generate metadata", err)
	//}
	//
	//media.Metadata = *metadata

	return &media, nil
}

//func NewMetadataFromTVDBEntry(entry tvdb.BasicMovieData) (*MediaMetadata, error) {
//	lg := clog.NewContextEmpty()
//
//	metadata := MediaMetadata{
//		FirstAired: entry.FirstAirTime,
//	}
//}
