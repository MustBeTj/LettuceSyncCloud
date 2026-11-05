package metadata

import (
	"database/sql"

	"github.com/Lettuce-Sync/Lettuce-Sync-Common/cdb"
)

// ---------------------------------------------------------------------------------------------------------------------

type StoredImage struct {
	ID     int64
	TVDBID int64
	Path   string
}

// ---------------------------------------------------------------------------------------------------------------------

type StoredMedia struct {
	ID       int64
	TVDBID   int64
	IMDBID   string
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
		&i.TVDBID,
		&i.IMDBID,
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

// ---------------------------------------------------------------------------------------------------------------------

type StoredMediaMDFirstRelease struct {
	Country string `json:"country"`
	Date    string `json:"date"`
	Details string `json:"details"`
}

type StoredMediaMDTrailer struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Runtime int    `json:"runtime"`
}

type StoredMediaMDPerson struct {
	ID               int64  `json:"id"`
	Role             string `json:"role"`
	CharacterName    string `json:"characterName,omitempty"`
	CharacterImageID int64  `json:"characterImageId,omitempty"`
}

type StoredMediaMD struct {
	ImageID          int64                      `json:"imageId"`
	Runtime          int                        `json:"runtime"`
	OriginalCountry  string                     `json:"originalCountry"`
	OriginalLanguage string                     `json:"originalLanguage"`
	Status           string                     `json:"status"`
	FirstRelease     *StoredMediaMDFirstRelease `json:"firstRelease"`
	Trailers         []StoredMediaMDTrailer     `json:"trailers"`
	People           []StoredMediaMDPerson      `json:"people"`
}

func (m *StoredMediaMD) Scan(value any) error {
	return cdb.Scan(value, m)
}

// ---------------------------------------------------------------------------------------------------------------------

type StoredPerson struct {
	ID     int64
	TVDBID int64
	IMDBID string
	Name   string
	Image  *Image
}

func (i *StoredPerson) MapRow(row cdb.RowScanner) error {
	var imageID sql.NullInt64
	var imagePath sql.NullString

	if err := cdb.MapRow(
		row,
		&i.ID,
		&i.TVDBID,
		&i.IMDBID,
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

type StoredGenre struct {
	ID     int64
	TVDBID int64
	Value  string
	Label  string
}

func (i *StoredGenre) MapRow(row cdb.RowScanner) error {
	if err := cdb.MapRow(
		row,
		&i.ID,
		&i.TVDBID,
		&i.Value,
		&i.Label,
	); err != nil {
		return err
	}

	return nil
}

type StoredTag struct {
	ID        int64
	TVDBID    int64
	Value     string
	Label     string
	Type      string
	TypeLabel string
}

func (i *StoredTag) MapRow(row cdb.RowScanner) error {
	if err := cdb.MapRow(
		row,
		&i.ID,
		&i.TVDBID,
		&i.Value,
		&i.Label,
		&i.Type,
		&i.TypeLabel,
	); err != nil {
		return err
	}

	return nil
}

type StoredRating struct {
	ID          int64
	TVDBID      int64
	Value       string
	Label       string
	Country     string
	Description string
}

func (i *StoredRating) MapRow(row cdb.RowScanner) error {
	if err := cdb.MapRow(
		row,
		&i.ID,
		&i.TVDBID,
		&i.Value,
		&i.Label,
		&i.Country,
		&i.Description,
	); err != nil {
		return err
	}

	return nil
}
