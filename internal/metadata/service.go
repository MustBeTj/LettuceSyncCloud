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
