package handlers

import (
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/services"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/capi"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/capperr"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/cutil"
	"github.com/gofiber/fiber/v2"
)

type MediaHandler struct {
	service *services.MediaService
}

func NewMediaHandler(service *services.MediaService) *MediaHandler {
	return &MediaHandler{service: service}
}

// ---------------------------------------------------------------------------------------------------------------------

type LookupSearchQuery struct {
	Name    *string
	Year    *int
	Season  *int
	Episode *int
}

func (h *MediaHandler) Lookup(c *fiber.Ctx) error {
	search := LookupSearchQuery{}
	if err := capi.BindRequestSearchQuery(c, &search); err != nil {
		return capi.ErrorResponse(c, err)
	}

	if cutil.StructIsEmpty(search) {
		return capi.ErrorResponse(c, capperr.ErrNotFound)
	}

	media, err := h.service.Lookup(services.LookupInput{
		Name:    search.Name,
		Year:    search.Year,
		Season:  search.Season,
		Episode: search.Episode,
	})

	if err != nil {
		return capi.ErrorResponse(c, err)
	}

	return c.JSON(media)
}
