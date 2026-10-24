package metadata

import (
	"database/sql"
	"errors"

	"github.com/Lettuce-Sync/Lettuce-Sync-Common/capperr"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/cdb"
	"github.com/Masterminds/squirrel"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{
		db: db,
	}
}

// ---------------------------------------------------------------------------------------------------------------------

type MatchInput struct {
	Name    *string
	Year    *int
	Season  *int
	Episode *int
	Refresh bool
}

func (s *Service) Match(input MatchInput) ([]Media, error) {
	//region @do refresh database
	if input.Refresh {
		// todo: refresh database records
	}
	//endregion

	query := squirrel.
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
		Where(cdb.SquirrelEq(squirrel.Eq{
			"name":    input.Name,
			"year":    input.Year,
			"season":  input.Season,
			"episode": input.Episode,
		})).
		Limit(10)

	rows, err := cdb.Query(s.db, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	media, err := cdb.MapRows[Media](rows)
	if errors.Is(err, sql.ErrNoRows) {
		// todo: refresh the database and try again
		return nil, capperr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return media, nil
}
