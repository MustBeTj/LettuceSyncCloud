package metadata

import (
	"context"
	"time"

	"github.com/Lettuce-Sync/Lettuce-Sync-Common/capi"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/capperr"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/cutil"
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// ---------------------------------------------------------------------------------------------------------------------

type SearchQuery struct {
	Name    *string
	Year    *int
	Season  *int
	Episode *int
	Refresh bool
}

func (h *Handler) Search(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	search := SearchQuery{}
	if err := capi.BindRequestQuery(c, &search); err != nil {
		return capi.ErrorResponse(c, err)
	}

	if cutil.StructIsEmpty(search) {
		return capi.ErrorResponse(c, capperr.ErrInvalidSearchQuery)
	}

	media, err := h.service.Search(ctx, SearchInput{
		Name:    search.Name,
		Year:    search.Year,
		Season:  search.Season,
		Episode: search.Episode,
		Refresh: search.Refresh,
	})

	if err != nil {
		return capi.ErrorResponse(c, err)
	}

	return c.JSON(media)
}
