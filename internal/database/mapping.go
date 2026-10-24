package database

import (
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/models"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/cdb"
)

func MapMediaRow(row cdb.RowScanner) (*models.Media, error) {
	var r models.Media

	if err := cdb.MapRow(
		row,
		&r.ID,
		&r.ImdbID,
		&r.Type,
		&r.Name,
		&r.Year,
		&r.Season,
		&r.Episode,
		&r.Metadata,
	); err != nil {
		return nil, err
	}

	return &r, nil
}
