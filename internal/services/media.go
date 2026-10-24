package services

import (
	"database/sql"
	"errors"

	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/database"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/models"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/capperr"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/cdb"
	"github.com/Masterminds/squirrel"
)

type MediaService struct {
	db *sql.DB
}

func NewMediaService(db *sql.DB) *MediaService {
	return &MediaService{db: db}
}

// ---------------------------------------------------------------------------------------------------------------------

type LookupInput struct {
	Name    *string
	Year    *int
	Season  *int
	Episode *int
}

func (s *MediaService) Lookup(input LookupInput) (*models.Media, error) {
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
		}))

	row, err := cdb.QueryRow(s.db, query)
	if err != nil {
		return nil, err
	}

	media, err := database.MapMediaRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, capperr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return media, nil
}
