package server

import (
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"centroid-pricing/internal/cache"
	db "centroid-pricing/internal/database"
	"centroid-pricing/internal/service"
	utils "centroid-pricing/internal/utility"
)

type FiberServer struct {
	*fiber.App

	DB                   db.Service
	Cache                cache.Service
	SymbolHistoryService service.SymbolHistoryService
}

func New() *FiberServer {
	server := &FiberServer{
		App: fiber.New(fiber.Config{
			ServerHeader: "centroid-pricing",
			AppName:      "centroid-pricing",
		}),

		DB:                   db.New(),
		Cache:                cache.New(),
		SymbolHistoryService: service.NewSymbolHistoryService(),
	}

	writer := utils.GetLogWriter()
	if os.Getenv("APP_ENV") == "local" {
		writer = utils.GetLogMultiWriter()
	}
	// Add logger middleware to log all requests
	server.Use(logger.New(logger.Config{
		Format:     "${time} | ${status} | ${latency} | ${method} | ${path}\n",
		TimeFormat: "2006-01-02 15:04:05",
		Output:     writer,
	}))

	return server
}
