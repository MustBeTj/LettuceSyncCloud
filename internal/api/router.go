package api

import (
	"embed"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

type Router struct {
	App           *fiber.App
	EmbedFrontend embed.FS
}

func (r *Router) SetupRoutes() {
	r.App.Use(logger.New())

	api := r.App.Group("/api/v1")
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
}
