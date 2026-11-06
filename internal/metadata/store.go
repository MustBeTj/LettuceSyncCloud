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

func (s *Store) GetImage(ctx context.Context, id int64) (*Image, error) {
	builder := squirrel.
		Select("id", "path").
		From("ls_images").
		Where(squirrel.Eq{"id": id})

	image, err := cdb.QueryRowContext[Image](ctx, s.metadataDB, builder)
	if err != nil {
		return nil, cerr.WithSqlNotFoundMsg(err, "image not found: '%d", id)
	}

	return image, nil
}

// ---------------------------------------------------------------------------------------------------------------------

type GetMediaListFilter struct {
	Type     MediaType
	Name     *string
	Year     *string
	SeriesID *int64
	Season   *int
	Episode  *int
}

func (s *Store) GetMediaList(ctx context.Context, filter GetMediaListFilter) ([]StoredMedia, error) {
	query, args, err := squirrel.
		Select(
			"id",
			"imdb_id",
			"type",
			"name",
			"year",
			"series_id",
			"season",
			"episode",
			"metadata",
		).
		From("ls_media").
		Where(cdb.NonNilEq(squirrel.Eq{
			"type":      filter.Type,
			"name":      filter.Name,
			"year":      filter.Year,
			"series_id": filter.SeriesID,
			"season":    filter.Season,
			"episode":   filter.Episode,
		})).
		Limit(10).
		ToSql()

	if err != nil {
		return []StoredMedia{}, err
	}

	// query results
	rows, err := s.metadataDB.QueryContext(ctx, query, args...)
	if err != nil {
		return []StoredMedia{}, err
	}
	defer rows.Close()

	// map results
	media, err := cdb.MapRows[StoredMedia](rows)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = nil
		}
		return []StoredMedia{}, err
	}

	return media, nil
}

// ---------------------------------------------------------------------------------------------------------------------

func (s *Store) GetPeople(ctx context.Context, mediaID int64) ([]StoredPerson, error) {
	query, args, err := squirrel.
		Select(
			"p.id",
			"p.imdb_id",
			"p.name",
			"img.id AS image_id",
			"img.path AS image_path",
		).
		From("ls_people AS p").
		Join("ls_media_relations AS r ON r.related_id = p.id").
		LeftJoin("ls_images AS img ON img.id = p.image_id").
		Where(squirrel.Eq{
			"r.media_id":      mediaID,
			"r.relation_type": RelationTypePerson,
		}).
		ToSql()

	if err != nil {
		return []StoredPerson{}, err
	}

	// query results
	rows, err := s.metadataDB.QueryContext(ctx, query, args...)
	if err != nil {
		return []StoredPerson{}, err
	}
	defer rows.Close()

	// map results
	people, err := cdb.MapRows[StoredPerson](rows)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = nil
		}
		return []StoredPerson{}, err
	}

	return people, nil
}

func (s *Store) GetGenres(ctx context.Context, mediaID int64) ([]MediaGenre, error) {
	query, args, err := squirrel.
		Select(
			"g.id",
			"g.value",
			"g.label",
		).
		From("ls_genres AS g").
		Join("ls_media_relations AS r ON r.related_id = g.id").
		Where(squirrel.Eq{
			"r.media_id":      mediaID,
			"r.relation_type": RelationTypeGenre,
		}).
		ToSql()

	if err != nil {
		return []MediaGenre{}, err
	}

	// query results
	rows, err := s.metadataDB.QueryContext(ctx, query, args...)
	if err != nil {
		return []MediaGenre{}, err
	}
	defer rows.Close()

	// map results
	genres, err := cdb.MapRows[MediaGenre](rows)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = nil
		}
		return []MediaGenre{}, err
	}

	return genres, nil
}

func (s *Store) GetTags(ctx context.Context, mediaID int64) ([]MediaTag, error) {
	query, args, err := squirrel.
		Select(
			"t.id",
			"t.value",
			"t.label",
			"tt.value AS type_value",
			"tt.label AS type_label",
		).
		From("ls_tags AS t").
		Join("ls_media_relations AS r ON r.related_id = t.id").
		LeftJoin("ls_tag_types AS tt ON tt.id = t.type_id").
		Where(squirrel.Eq{
			"r.media_id":      mediaID,
			"r.relation_type": RelationTypeTag,
		}).
		ToSql()

	if err != nil {
		return []MediaTag{}, err
	}

	// query results
	rows, err := s.metadataDB.QueryContext(ctx, query, args...)
	if err != nil {
		return []MediaTag{}, err
	}
	defer rows.Close()

	// map results
	tags, err := cdb.MapRows[MediaTag](rows)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = nil
		}
		return []MediaTag{}, err
	}

	return tags, nil
}

func (s *Store) GetRatings(ctx context.Context, mediaID int64) ([]MediaRating, error) {
	query, args, err := squirrel.
		Select(
			"rt.id",
			"rt.value",
			"rt.label",
			"rt.country",
			"rt.description",
		).
		From("ls_ratings AS rt").
		Join("ls_media_relations AS r ON r.related_id = rt.id").
		Where(squirrel.Eq{
			"r.media_id":      mediaID,
			"r.relation_type": RelationTypeRating,
		}).
		ToSql()

	if err != nil {
		return []MediaRating{}, err
	}

	// query results
	rows, err := s.metadataDB.QueryContext(ctx, query, args...)
	if err != nil {
		return []MediaRating{}, err
	}
	defer rows.Close()

	// map results
	ratings, err := cdb.MapRows[MediaRating](rows)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = nil
		}
		return []MediaRating{}, err
	}

	return ratings, nil
}

// ---------------------------------------------------------------------------------------------------------------------

type HasCompletedSearchFilter struct {
	Type    MediaType
	Name    string
	Year    string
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
	Year    string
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
