package metadata

import (
	"context"
	"fmt"
	"time"

	"github.com/Lettuce-Sync/Lettuce-Sync-Common/capi"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/cerr"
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

func (h *Handler) Test(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()
	h.service.Test(ctx)
	return c.SendStatus(200)
}

// ---------------------------------------------------------------------------------------------------------------------

type SearchMovieQuery struct {
	Name    string
	Year    string
	Refresh bool
}

func (h *Handler) SearchMovie(c *fiber.Ctx) error {
	fmt.Println("searching movie")
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	search := SearchMovieQuery{}
	if err := capi.BindRequestQuery(c, &search); err != nil {
		return capi.ErrorResponse(c, err)
	}

	if cutil.StructIsEmpty(search) {
		return capi.ErrorResponse(c, cerr.ErrInvalidSearchQuery)
	}

	movies, err := h.service.SearchMovie(ctx, SearchMovieInput{
		Name:    search.Name,
		Year:    search.Year,
		Refresh: search.Refresh,
	})

	if err != nil {
		return capi.ErrorResponse(c, err)
	}

	return c.JSON(movies)
}
