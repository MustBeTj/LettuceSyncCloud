package metadata

import "github.com/Lettuce-Sync/Lettuce-Sync-Common/cdb"

type MediaType string

const (
	MediaTypeMovie  MediaType = "movie"
	MediaTypeSeries MediaType = "series"
)

type RelationType string

const (
	RelationTypeGenre  RelationType = "genre"
	RelationTypePerson RelationType = "person"
	RelationTypeRating RelationType = "rating"
	RelationTypeTag    RelationType = "tag"
)

// ---------------------------------------------------------------------------------------------------------------------

type Image struct {
	ID   int64  `json:"id"`
	Path string `json:"path"`
}

func (i *Image) MapRow(row cdb.RowScanner) error {
	if err := cdb.MapRow(
		row,
		&i.ID,
		&i.Path,
	); err != nil {
		return err
	}

	return nil
}

// ---------------------------------------------------------------------------------------------------------------------

type Media struct {
	ID       int64     `json:"id"`
	ImdbID   string    `json:"imdbId"`
	Type     MediaType `json:"type"`
	Name     string    `json:"name"`
	Year     string    `json:"year"`
	SeriesID *int64    `json:"seriesId,omitempty"`
	Season   *int      `json:"season,omitempty"`
	Episode  *int      `json:"episode,omitempty"`
	Metadata MediaMD   `json:"metadata"`
}

type MediaGenre struct {
	ID    int64  `json:"id"`
	Value string `json:"value"`
	Label string `json:"label"`
}

func (i *MediaGenre) MapRow(row cdb.RowScanner) error {
	if err := cdb.MapRow(
		row,
		&i.ID,
		&i.Value,
		&i.Label,
	); err != nil {
		return err
	}

	return nil
}

type MediaTag struct {
	ID        int64  `json:"id"`
	Value     string `json:"value"`
	Label     string `json:"label"`
	Type      string `json:"type"`
	TypeLabel string `json:"typeLabel"`
}

func (i *MediaTag) MapRow(row cdb.RowScanner) error {
	if err := cdb.MapRow(
		row,
		&i.ID,
		&i.Value,
		&i.Label,
		&i.Type,
		&i.TypeLabel,
	); err != nil {
		return err
	}

	return nil
}

type MediaRating struct {
	ID          int64  `json:"id"`
	Value       string `json:"value"`
	Label       string `json:"label"`
	Country     string `json:"country"`
	Description string `json:"description"`
}

func (i *MediaRating) MapRow(row cdb.RowScanner) error {
	if err := cdb.MapRow(
		row,
		&i.ID,
		&i.Value,
		&i.Label,
		&i.Country,
		&i.Description,
	); err != nil {
		return err
	}

	return nil
}

// ---------------------------------------------------------------------------------------------------------------------

type MediaMDFirstRelease struct {
	Country string `json:"country"`
	Date    string `json:"date"`
	Details string `json:"details"`
}

type MediaMDTrailer struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Runtime int    `json:"runtime"`
}

type MediaMDPerson struct {
	ID             int64  `json:"id"`
	ImdbID         string `json:"imdbId"`
	PersonName     string `json:"personName"`
	PersonRole     string `json:"personRole"`
	PersonImage    *Image `json:"personImage"`
	CharacterName  string `json:"characterName,omitempty"`
	CharacterImage *Image `json:"characterImage,omitempty"`
}

type MediaMD struct {
	Image            *Image               `json:"image"`
	Runtime          int                  `json:"runtime"`
	OriginalCountry  string               `json:"originalCountry"`
	OriginalLanguage string               `json:"originalLanguage"`
	Status           string               `json:"status"`
	FirstRelease     *MediaMDFirstRelease `json:"firstRelease"`
	Trailers         []MediaMDTrailer     `json:"trailers"`
	People           []MediaMDPerson      `json:"people"`
	Genres           []MediaGenre         `json:"genres"`
	Tags             []MediaTag           `json:"tags"`
	Ratings          []MediaRating        `json:"ratings"`
}
