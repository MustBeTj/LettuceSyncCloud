package metadata

import (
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
}

func (h *Handler) Search(c *fiber.Ctx) error {
	search := SearchQuery{}
	if err := capi.BindRequestQuery(c, &search); err != nil {
		return capi.ErrorResponse(c, err)
	}

	if cutil.StructIsEmpty(search) {
		return capi.ErrorResponse(c, capperr.ErrNotFound)
	}

	media, err := h.service.Match(MatchInput{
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
