package metadata

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/metadata/providers"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/cdb"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/cerr"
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
	Type    MediaType
	Name    string
	Year    *int
	Season  *int
	Episode *int
}

func (s *Store) MediaList(ctx context.Context, filter MediaListFilter) ([]Media, error) {
	logctx := clog.NewContext(clog.LogArgs{
		"filter": clog.Pretty(filter),
	})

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
			"type":    filter.Type,
			"name":    filter.Name,
			"year":    filter.Year,
			"season":  filter.Season,
			"episode": filter.Episode,
		})).
		Limit(10).
		ToSql()

	if err != nil {
		return []Media{}, logctx.Err(cerr.MsgMakeSqlQuery, err)
	}

	// query results
	rows, err := s.metadataDB.QueryContext(ctx, query, args...)
	if err != nil {
		return []Media{}, logctx.Err("could not retrieve metadata", err)
	}
	defer rows.Close()

	// map results
	media, err := cdb.MapRows[Media](rows)
	if errors.Is(err, sql.ErrNoRows) || len(media) == 0 {
		return []Media{}, nil
	}
	if err != nil {
		return []Media{}, logctx.Err("could not map metadata", err)
	}

	return media, nil
}

// ---------------------------------------------------------------------------------------------------------------------

type HasCompletedSearchFilter struct {
	Type    MediaType
	Name    string
	Year    *int
	Season  *int
	Episode *int
}

func (s *Store) HasCompletedSearch(
	ctx context.Context,
	provider providers.Provider,
	filter HasCompletedSearchFilter,
) (bool, error) {
	logctx := clog.NewContext(clog.LogArgs{
		"provider": provider,
		"search":   clog.Pretty(filter),
	})

	query, args, err := squirrel.
		Select("id").
		From("search_cache").
		Where(squirrel.Eq{
			"provider": provider,
			"type":     filter.Type,
			"name":     filter.Name,
			"year":     filter.Year,
			"season":   filter.Season,
			"episode":  filter.Episode,
		}).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()

	if err != nil {
		return false, logctx.MakeQueryErr(err)
	}

	var id int64
	if err := s.postgresDB.QueryRowContext(ctx, query, args...).Scan(&id); err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			// okay, just means the search wasn't completed before
			return false, nil
		default:
			return false, logctx.Err("could not determine search status", err)
		}
	}

	return true, nil
}

type SaveCompletedSearchData struct {
	Type    MediaType
	Name    string
	Year    *int
	Season  *int
	Episode *int
}

func (s *Store) SaveCompletedSearch(
	ctx context.Context,
	provider providers.Provider,
	search SaveCompletedSearchData,
) error {
	logctx := clog.NewContext(clog.LogArgs{
		"search": clog.Pretty(search),
	})

	query, args, err := squirrel.
		Insert("search_cache").
		Columns("provider", "type", "name", "year", "season", "episode").
		Values(
			provider,
			search.Type,
			search.Name,
			search.Year,
			search.Season,
			search.Episode,
		).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()

	if err != nil {
		return logctx.MakeQueryErr(err)
	}

	if _, err = s.postgresDB.ExecContext(ctx, query, args...); err != nil {
		return logctx.Err("could not save completed search", err)
	}

	return nil
}

// ---------------------------------------------------------------------------------------------------------------------

func (s Store) GetProviderCredentials(
	ctx context.Context,
	provider providers.Provider,
) (*providers.ProviderCredentials, error) {
	logctx := clog.NewContextEmpty()

	query, args, err := squirrel.
		Select("api_key", "access_token").
		From("provider_credentials").
		Where(squirrel.Eq{"provider": provider}).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()

	if err != nil {
		return nil, logctx.MakeQueryErr(err)
	}

	var credentials providers.ProviderCredentials
	if err := s.postgresDB.QueryRowContext(ctx, query, args...).Scan(
		&credentials.APIKey,
		&credentials.AccessToken,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = fmt.Errorf("invalid provider match for '%s'", provider)
		}
		return nil, logctx.Err("could not retrieve provider credentials", err)
	}

	return &credentials, nil
}

// ---------------------------------------------------------------------------------------------------------------------

func (s Store) UpdateProviderAccessToken(
	ctx context.Context,
	provider providers.Provider,
	accessToken string,
) error {
	logctx := clog.NewContext(clog.LogArgs{
		"provider":    provider,
		"accessToken": accessToken,
	})

	query, args, err := squirrel.
		Update("provider_credentials").
		Set("access_token", accessToken).
		Where(squirrel.Eq{"provider": provider}).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()

	if err != nil {
		return logctx.MakeQueryErr(err)
	}

	_, err = s.postgresDB.ExecContext(ctx, query, args...)
	if err != nil {
		return logctx.Err("could not update provider access token", err)
	}

	return nil
}
