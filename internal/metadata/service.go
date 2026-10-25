package metadata

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Lettuce-Sync/Lettuce-Sync-Common/clog"
)

type Service struct {
	store *Store
}

func NewService(store *Store) *Service {
	return &Service{
		store: store,
	}
}

// ---------------------------------------------------------------------------------------------------------------------

type SearchInput struct {
	Name    *string
	Year    *int
	Season  *int
	Episode *int
	Refresh bool
}

func (s *Service) Search(ctx context.Context, input SearchInput) ([]Media, error) {
	if input.Refresh {
		if err := s.refreshMetadata(ctx, input); err != nil {
			return []Media{}, err
		}
	}

	media, err := s.findMetadata(ctx, input)

	if len(media) == 0 {
		if input.Refresh {
			return []Media{}, nil // already refreshed
		}
		input.Refresh = true
		return s.Search(ctx, input) // search again, forcing a refresh
	}

	return media, err
}

func (s *Service) findMetadata(ctx context.Context, input SearchInput) ([]Media, error) {
	media, err := s.store.MediaList(ctx, MediaListFilter{
		Name:    input.Name,
		Year:    input.Year,
		Season:  input.Season,
		Episode: input.Episode,
	})

	if errors.Is(err, sql.ErrNoRows) {
		return []Media{}, nil
	}

	if err != nil {
		return []Media{}, err
	}

	return media, nil
}

func (s *Service) refreshMetadata(ctx context.Context, input SearchInput) error {
	hasCompletedSearch, err := s.store.HasCompletedSearch(ctx, "tvdb", input)
	if err != nil {
		return err
	}

	if hasCompletedSearch {
		return nil
	}

	if err := s.store.SaveCompletedSearch(ctx, "tvdb", input); err != nil {
		return err
	}

	// todo: refresh metadata
	clog.InfoValue("refreshing metadata", true)

	return nil
}
