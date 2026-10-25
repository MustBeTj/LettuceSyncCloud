package metadata

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Lettuce-Sync/Lettuce-Sync-Common/cdb"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/clog"
	"github.com/Masterminds/squirrel"
)

type Store struct {
	postgresDB *sql.DB
	metadataDB *sql.DB
}

func NewStore(postgresDB *sql.DB, metadataDB *sql.DB) *Store {
	return &Store{
		postgresDB: postgresDB,
		metadataDB: metadataDB,
	}
}

// ---------------------------------------------------------------------------------------------------------------------

type MediaListFilter struct {
	Name    *string
	Year    *int
	Season  *int
	Episode *int
}

func (s *Store) MediaList(ctx context.Context, filter MediaListFilter) ([]Media, error) {
	query, args, err := squirrel.
		Select(
			"id",
			"imdbid",
			"type",
			"name",
			"year",
			"season",
			"episode",
			"metadata",
		).
		From("media").
		Where(cdb.NonNilEq(squirrel.Eq{
			"name":    filter.Name,
			"year":    filter.Year,
			"season":  filter.Season,
			"episode": filter.Episode,
		})).
		Limit(10).
		ToSql()

	if err != nil {
		clog.ErrorTrace("could not build query", clog.LogArgs{
			"input": clog.Pretty(filter),
			"error": err,
		})
		return []Media{}, err
	}

	rows, err := s.metadataDB.QueryContext(ctx, query, args...)
	if err != nil {
		clog.ErrorTrace("could not retrieve metadata", clog.LogArgs{
			"input": clog.Pretty(filter),
			"error": err,
		})
		return []Media{}, err
	}
	defer rows.Close()

	media, err := cdb.MapRows[Media](rows)
	if errors.Is(err, sql.ErrNoRows) || len(media) == 0 {
		return []Media{}, nil
	}
	if err != nil {
		clog.ErrorTrace("could not map metadata", clog.LogArgs{
			"input": clog.Pretty(filter),
			"error": err,
		})
		return []Media{}, err
	}

	return media, nil
}

// ---------------------------------------------------------------------------------------------------------------------

func (s *Store) HasCompletedSearch(ctx context.Context, provider string, search SearchInput) (bool, error) {
	query, args, err := squirrel.
		Select("id").
		From("search_cache").
		Where(squirrel.Eq{
			"provider": provider,
			"name":     search.Name,
			"year":     search.Year,
			"season":   search.Season,
			"episode":  search.Episode,
		}).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()

	if err != nil {
		clog.ErrorTrace("could not build query", clog.LogArgs{
			"input": clog.Pretty(search),
			"error": err,
		})
		return false, nil
	}

	var id int64
	if err := s.postgresDB.QueryRowContext(ctx, query, args...).Scan(&id); err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return false, nil
		default:
			clog.ErrorTrace("could not determine search status", clog.LogArgs{
				"input": clog.Pretty(search),
				"error": err,
			})
			return false, err
		}
	}

	return true, nil
}

func (s *Store) SaveCompletedSearch(ctx context.Context, provider string, search SearchInput) error {
	query, args, err := squirrel.
		Insert("search_cache").
		Columns("provider", "name", "year", "season", "episode").
		Values(
			provider,
			search.Name,
			search.Year,
			search.Season,
			search.Episode,
		).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()

	if err != nil {
		clog.ErrorTrace("could not build query", clog.LogArgs{
			"input": clog.Pretty(search),
			"error": err,
		})
		return err
	}

	if _, err = s.postgresDB.ExecContext(ctx, query, args...); err != nil {
		clog.ErrorTrace("could not save search status", clog.LogArgs{
			"input": clog.Pretty(search),
			"error": err,
		})
		return err
	}

	return nil
}
