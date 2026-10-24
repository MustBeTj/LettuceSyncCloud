package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/api"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/api/handlers"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/config"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/database"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/services"
	"github.com/gofiber/fiber/v2"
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

	//region @setup services
	mediaService := services.NewMediaService(metadataDB)
	//endregion

	//region @setup handlers
	mediaHandler := handlers.NewMediaHandler(mediaService)
	//endregion

	router := api.Router{
		App:          app,
		MediaHandler: mediaHandler,
	}
	router.SetupRoutes()

	_ = app.Listen(":8085")
}
