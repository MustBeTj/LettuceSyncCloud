package main

import (
	"embed"
	"log"
	"log/slog"
	"os"
	"path"

	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/api"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/api/handlers"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/database"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/filesystem"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/jobs"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/services"
	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/util"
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

	app.Debug = os.Getenv("DEBUG") == "true"

	//region @setup database
	dataDir := util.Default(os.Getenv("DATA_DIR"), "/data")

	db, err := database.Open(path.Join(dataDir, "lettuce.db"))
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()
	//endregion

	//region @setup services
	libraryService := services.NewLibraryService(db)
	mediaService := services.NewMediaService(db)
	jobsService := services.NewJobsService(db)
	//endregion

	//region @setup scanner
	scanner := filesystem.NewScanner(libraryService, mediaService)
	//endregion

	//region @setup task manager
	worker := jobs.NewWorker(scanner)
	jobsManager := jobs.NewJobsManager(worker, jobsService)
	jobsManager.RestorePendingJobs()
	jobsManager.Start()
	//endregion

	//region @setup handlers
	libraryHandler := handlers.NewLibraryHandler(libraryService)
	mediaHandler := handlers.NewMediaHandler(mediaService)
	jobsHandler := handlers.NewJobsHandler(jobsService, jobsManager)
	//endregion

	//region @setup routing
	router := api.Router{
		App:            app,
		EmbedFrontend:  embedFrontend,
		LibraryHandler: libraryHandler,
		MediaHandler:   mediaHandler,
		TaskHandler:    jobsHandler,
	}

	router.SetupRoutes()
	//endregion

	port := util.Default(os.Getenv("PORT"), "8080")
	_ = app.Listen(":" + port)
}
