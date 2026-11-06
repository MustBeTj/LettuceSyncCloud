package metadata

import (
	"database/sql"

	"github.com/Lettuce-Sync/Lettuce-Sync-Common/cdb"
)

// ---------------------------------------------------------------------------------------------------------------------

type StoredMedia struct {
	ID       int64
	ImdbID   string
	Type     MediaType
	Name     string
	Year     string
	SeriesID *int64
	Season   *int
	Episode  *int
	Metadata StoredMediaMD
}

func (i *StoredMedia) MapRow(row cdb.RowScanner) error {
	if err := cdb.MapRow(
		row,
		&i.ID,
		&i.ImdbID,
		&i.Type,
		&i.Name,
		&i.Year,
		&i.SeriesID,
		&i.Season,
		&i.Episode,
		&i.Metadata,
	); err != nil {
		return err
	}

	return nil
}

type StoredMediaRelations struct {
	People  []StoredPerson
	Genres  []MediaGenre
	Tags    []MediaTag
	Ratings []MediaRating
}

// ---------------------------------------------------------------------------------------------------------------------

type StoredPerson struct {
	ID     int64
	ImdbID string
	Name   string
	Image  *Image
}

func (i *StoredPerson) MapRow(row cdb.RowScanner) error {
	var imageID sql.NullInt64
	var imagePath sql.NullString

	if err := cdb.MapRow(
		row,
		&i.ID,
		&i.ImdbID,
		&i.Name,
		&imageID,
		&imagePath,
	); err != nil {
		return err
	}

	if imageID.Valid {
		i.Image = &Image{
			ID:   imageID.Int64,
			Path: imagePath.String,
		}
	}

	return nil
}

// ---------------------------------------------------------------------------------------------------------------------

type StoredMediaMDPerson struct {
	ID               int64  `json:"id"`
	Role             string `json:"role"`
	CharacterName    string `json:"characterName"`
	CharacterImageID *int64 `json:"characterImageId"`
}

type StoredMediaMD struct {
	ImageID          *int64                `json:"imageId"`
	Runtime          int                   `json:"runtime"`
	OriginalCountry  string                `json:"originalCountry"`
	OriginalLanguage string                `json:"originalLanguage"`
	Status           string                `json:"status"`
	FirstRelease     *MediaMDFirstRelease  `json:"firstRelease"`
	Trailers         []MediaMDTrailer      `json:"trailers"`
	People           []StoredMediaMDPerson `json:"people"`
}

func (m *StoredMediaMD) Scan(value any) error {
	return cdb.Scan(value, m)
}
