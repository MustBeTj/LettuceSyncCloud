package metadata

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(router fiber.Router, handler *Handler) {
	router.Get("/test", handler.Test)
	router.Get("/movie/search", handler.SearchMovie)
}
