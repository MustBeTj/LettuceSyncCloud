package main

import (
	"embed"
	"log"
	"log/slog"
	"os"
	"path"

	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/api"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/config"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/database"
	"github.com/gofiber/fiber/v2"
)

//go:embed all:dist
var embedFrontend embed.FS

func main() {
	app := fiber.New(fiber.Config{
		AppName:               "Lettuce Sync Media Server API v1",
		DisableStartupMessage: true,
	})

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}))

	slog.SetDefault(logger)

	config.Debug = os.Getenv("DEBUG") == "true"

	//region @setup database
	db, err := database.Open(path.Join("/data", "lettuce.db"))
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()
	//endregion

	//region @setup services
	//endregion

	//region @setup handlers
	//endregion

	//region @setup routing
	router := api.Router{
		App:           app,
		EmbedFrontend: embedFrontend,
	}

	router.SetupRoutes()
	//endregion

	_ = app.Listen(":8085")
}
