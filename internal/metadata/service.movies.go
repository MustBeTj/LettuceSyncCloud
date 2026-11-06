package metadata

import (
	"context"
	"strconv"

	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/metadata/providers"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/metadata/providers/tvdb"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/clog"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/cutil"
)

type SearchMovieInput struct {
	Name    string
	Year    string
	Refresh bool
}

func (s *Service) SearchMovie(ctx context.Context, input SearchMovieInput) ([]Media, error) {
	lg := clog.NewContext(clog.LogArgs{
		"input": clog.Pretty(input),
	})

	if input.Refresh {
		if err := s.refreshMovies(ctx, input); err != nil {
			return []Media{}, lg.Err("could not refresh movie list", err)
		}
	}

	storedMediaList, err := s.store.GetMediaList(ctx, GetMediaListFilter{
		Type: MediaTypeMovie,
		Name: &input.Name,
		Year: &input.Year,
	})

	//if errors.Is(err, sql.ErrNoRows) {
	//	if input.Refresh {
	//		return []Movie{}, nil // already refreshed
	//	}
	//
	//	lg.DebugMsg("forcing refresh")
	//	input.Refresh = true
	//	return s.SearchMovie(ctx, input)
	//}

	if err != nil {
		return []Media{}, lg.Err("could not retrieve media list", err)
	}

	var mediaList []Media
	for _, storedMedia := range storedMediaList {
		mediaList = append(mediaList, s.resolveMedia(ctx, storedMedia))
	}

	return mediaList, nil
}

// ---------------------------------------------------------------------------------------------------------------------

func (s *Service) resolveMedia(ctx context.Context, storedMedia StoredMedia) Media {
	mediaRelations := s.getMediaRelations(ctx, storedMedia.ID)

	mediaMD := MediaMD{
		Image:            s.resolveImage(ctx, storedMedia.Metadata.ImageID),
		Runtime:          storedMedia.Metadata.Runtime,
		OriginalCountry:  storedMedia.Metadata.OriginalCountry,
		OriginalLanguage: storedMedia.Metadata.OriginalLanguage,
		Status:           storedMedia.Metadata.Status,
		FirstRelease:     storedMedia.Metadata.FirstRelease,
		Trailers:         storedMedia.Metadata.Trailers,
		Genres:           mediaRelations.Genres,
		Tags:             mediaRelations.Tags,
		Ratings:          mediaRelations.Ratings,
	}

	mediaMD.People = cutil.FilterMap(storedMedia.Metadata.People, func(mdPerson StoredMediaMDPerson) *MediaMDPerson {
		storedPerson := cutil.Find(mediaRelations.People, func(p StoredPerson) bool {
			return p.ID == mdPerson.ID
		})

		if storedPerson == nil {
			return nil
		}

		return &MediaMDPerson{
			ID:             storedPerson.ID,
			ImdbID:         storedPerson.ImdbID,
			PersonName:     storedPerson.Name,
			PersonRole:     mdPerson.Role,
			PersonImage:    storedPerson.Image,
			CharacterName:  mdPerson.CharacterName,
			CharacterImage: s.resolveImage(ctx, mdPerson.CharacterImageID),
		}
	})

	return Media{
		ID:       storedMedia.ID,
		ImdbID:   storedMedia.ImdbID,
		Type:     storedMedia.Type,
		Name:     storedMedia.Name,
		Year:     storedMedia.Year,
		SeriesID: storedMedia.SeriesID,
		Season:   storedMedia.Season,
		Episode:  storedMedia.Episode,
		Metadata: mediaMD,
	}
}

func (s *Service) getMediaRelations(ctx context.Context, mediaID int64) StoredMediaRelations {
	output := StoredMediaRelations{}

	people, err := s.store.GetPeople(ctx, mediaID)
	if err == nil {
		output.People = people
	}

	genres, err := s.store.GetGenres(ctx, mediaID)
	if err == nil {
		output.Genres = genres
	}

	tags, err := s.store.GetTags(ctx, mediaID)
	if err == nil {
		output.Tags = tags
	}

	ratings, err := s.store.GetRatings(ctx, mediaID)
	if err == nil {
		output.Ratings = ratings
	}

	return output
}

func (s *Service) resolveImage(ctx context.Context, id *int64) *Image {
	if id == nil {
		return nil
	}

	image, err := s.store.GetImage(ctx, *id)
	if err != nil {
		return nil
	}

	return &Image{
		ID:   image.ID,
		Path: image.Path,
	}
}

// ---------------------------------------------------------------------------------------------------------------------

func (s *Service) extendMovieData(
	ctx context.Context,
	basicData tvdb.BasicMovieData,
) (*Media, error) {
	lg := clog.NewContext(clog.LogArgs{
		"id": basicData.ID,
	})

	id, err := strconv.Atoi(basicData.ID)
	if err != nil {
		return nil, lg.Err("could not use ID as integer", err)
	}

	movie, err := s.tvdbProvider.GetExtendedMovie(ctx, id)
	if err != nil {
		return nil, lg.Err("could not retrieve extended movie", err)
	}

	media, err := NewMediaFromTVDBEntry(MediaTypeMovie, *movie)
	if err != nil {
		return nil, lg.Err("could not make media from movie", err)
	}

	return media, nil
}

func (s *Service) refreshMovies(ctx context.Context, input SearchMovieInput) error {
	lg := clog.NewContext(clog.LogArgs{
		"input": clog.Pretty(input),
	})

	searchCompleted, err := s.store.HasCompletedSearch(ctx, providers.ProviderTVDB, HasCompletedSearchFilter{
		Type: MediaTypeMovie,
		Name: input.Name,
		Year: input.Year,
	})

	if err != nil {
		return lg.Err("could not determine search status", err)
	}

	if searchCompleted {
		// do not refresh
		return nil
	}

	entries, err := s.tvdbProvider.SearchMovies(ctx, tvdb.SearchMoviesFilter{
		Name: input.Name,
		Year: input.Year,
	})

	if err != nil {
		return lg.Err("could not refresh movies", err)
	}

	var movies []Media
	for _, basicData := range entries {
		movie, err := s.extendMovieData(ctx, basicData)

		if err != nil {
			clog.DebugTrace("skipping movie", clog.LogArgs{
				"id": basicData.ID,
			})
			continue
		}

		if movie != nil {
			movies = append(movies, *movie)
		}
	}

	// todo: handle entries
	clog.DebugValue("matches", clog.Pretty(entries))

	//if err := s.store.SaveCompletedSearch(ctx, providers.ProviderTVDB, SaveCompletedSearchData{
	//	Type: MediaTypeMovie,
	//	Name: input.Name,
	//	Year: &input.Year,
	//}); err != nil {
	//	return lg.Err("could not save completed search results", err)
	//}

	return nil
}
