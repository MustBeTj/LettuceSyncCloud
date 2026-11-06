package metadata

import (
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/metadata/providers/tvdb"
)

// ---------------------------------------------------------------------------------------------------------------------

func NewMediaFromTVDBEntry(mediaType MediaType, extendedMovie tvdb.ExtendedMovieData) (*Media, error) {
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
