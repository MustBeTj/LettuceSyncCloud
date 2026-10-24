package api

import (
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/api/handlers"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

type Router struct {
	App          *fiber.App
	MediaHandler *handlers.MediaHandler
}

func (r *Router) SetupRoutes() {
	r.App.Use(logger.New())

	api := r.App.Group("/api/v1")
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	//region /metadata
	media := api.Group("/media")
	media.Get("/lookup", r.MediaHandler.Lookup)
	//endregion
}
