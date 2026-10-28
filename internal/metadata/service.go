package metadata

import (
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/metadata/providers/tvdb"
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
