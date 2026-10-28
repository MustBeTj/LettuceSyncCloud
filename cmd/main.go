package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/config"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/database"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/metadata"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/metadata/providers/tvdb"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	config.Debug = os.Getenv("DEBUG") == "true"

	app := fiber.New(fiber.Config{
		AppName:               "Lettuce Sync Media Server API v1",
		DisableStartupMessage: true,
	})

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	})))

	//region @setup databases
	metadataDB, err := database.OpenMetadata(config.MetadataDBPath)
	if err != nil {
		log.Fatal(err)
	}
	defer metadataDB.Close()

	postgresDB, err := database.OpenPostgres(config.PostgresDBUrL)
	if err != nil {
		log.Fatal(err)
	}
	defer postgresDB.Close()
	//endregion

	metadataStore := metadata.NewStore(postgresDB, metadataDB)

	tvdbProvider := tvdb.NewClient(*metadataStore)

	metadataService := metadata.NewService(metadataStore, tvdbProvider)
	metadataHandler := metadata.NewHandler(metadataService)

	//region @setup api routes
	app.Use(logger.New())

	api := app.Group("/api/v1")
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	metadata.RegisterRoutes(api.Group("/metadata"), metadataHandler)
	//endregion

	_ = app.Listen(":8085")
}
