package metadata

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/metadata/providers"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/metadata/providers/tvdb"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/clog"
)

type SearchMovieInput struct {
	Name    string
	Year    int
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

	media, err := s.store.MediaList(ctx, MediaListFilter{
		Type: MediaTypeMovie,
		Name: input.Name,
		Year: &input.Year,
	})

	if errors.Is(err, sql.ErrNoRows) {
		if input.Refresh {
			return []Media{}, nil // already refreshed
		}

		lg.DebugMsg("forcing refresh")
		input.Refresh = true
		return s.SearchMovie(ctx, input)
	}

	if err != nil {
		return []Media{}, lg.Err("could not retrieve media list", err)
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
		Year: &input.Year,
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

	//var movies []Media{}
	//for _, entry := range entries {
	//	movie, err := s.tvdbProvider.
	//}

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
