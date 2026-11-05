package metadata

import (
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/metadata/providers/tvdb"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/cdb"
)

// ---------------------------------------------------------------------------------------------------------------------

type Movie struct {
	ID       int64         `json:"id"`
	ImdbID   string        `json:"imdbId"`
	Type     MediaType     `json:"type"`
	Name     string        `json:"name"`
	Year     int           `json:"year"`
	Metadata MovieMetadata `json:"metadata"`
}

func (m *Movie) MapRow(row cdb.RowScanner) error {
	if err := cdb.MapRow(
		row,
		&m.ID,
		&m.ImdbID,
		&m.Type,
		&m.Name,
		&m.Year,
		&m.Metadata,
	); err != nil {
		return err
	}

	return nil
}

// ---------------------------------------------------------------------------------------------------------------------

type mdMovieFirstRelease struct {
	Country string `json:"country"`
	Date    string `json:"date"`
	Details string `json:"details"`
}

type mdImage struct {
	ID     int64  `json:"id"`
	Path   string `json:"path"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type MovieMetadata struct {
	TVDBID           int                 `json:"tvdbid"`
	Name             string              `json:"name"`
	Year             string              `json:"year"`
	Image            int                 `json:"image"`
	Runtime          int                 `json:"runtime"`
	OriginalCountry  string              `json:"originalCountry"`
	OriginalLanguage string              `json:"originalLanguage"`
	FirstRelease     mdMovieFirstRelease `json:"firstRelease"`
	Status           string              `json:"status"`
	Trailers         []MediaMDTrailer    `json:"trailers"`
	Genres           []MediaMDGenre      `json:"genres"`
}

func (m *MovieMetadata) Scan(value any) error {
	return cdb.Scan(value, m)
}

// ---------------------------------------------------------------------------------------------------------------------

func NewMediaFromTVDBEntry(mediaType MediaType, extendedMovie tvdb.ExtendedMovieData) (*Movie, error) {
	//lg := clog.NewContextEmpty()

	//media := Movie{
	//	Type: mediaType,
	//	Name: extendedMovie.Name,
	//}
	//
	//// media.ImdbID
	//for _, source := range extendedMovie.RemoteIDs {
	//	if source.SourceName == "IMDB" {
	//		media.ImdbID = source.ID
	//	}
	//}
	//
	//// media.Year
	//if entry.Year != "" || entry.FirstAirTime != "" {
	//	year, err := strconv.Atoi(entry.Year)
	//
	//	if err != nil {
	//		entryDate, err := time.Parse("2006-01-02", entry.FirstAirTime)
	//		if err == nil {
	//			year = entryDate.Year()
	//		}
	//	}
	//
	//	if year > 0 {
	//		media.Year = &year
	//	}
	//}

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

	//return &media, nil

	return nil, nil
}

//func NewMetadataFromTVDBEntry(entry tvdb.BasicMovieData) (*MediaMetadata, error) {
//	lg := clog.NewContextEmpty()
//
//	metadata := MediaMetadata{
//		FirstAired: entry.FirstAirTime,
//	}
//}
