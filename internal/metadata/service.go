package metadata

import (
	"context"

	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/metadata/providers/tvdb"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/clog"
)

type Service struct {
	store        *Store
	tvdbProvider *tvdb.Client
}

func NewService(store *Store, tvdbProvider *tvdb.Client) *Service {
	return &Service{
		store:        store,
		tvdbProvider: tvdbProvider,
	}
}

// ---------------------------------------------------------------------------------------------------------------------

func (s *Service) Test(ctx context.Context) {
	_, err := s.SearchMovie(ctx, SearchMovieInput{
		Name: "Movie 1",
		Year: "2005",
	})

	if err != nil {
		clog.ErrorValue("test failed", err)
	}
}

// ---------------------------------------------------------------------------------------------------------------------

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
