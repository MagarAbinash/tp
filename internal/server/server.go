package server

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"centroid-pricing/internal/cache"
	db "centroid-pricing/internal/database"
)

type FiberServer struct {
	*fiber.App

	DB    db.Service
	Cache cache.Service
}

func New() *FiberServer {
	server := &FiberServer{
		App: fiber.New(fiber.Config{
			ServerHeader: "centroid-pricing",
			AppName:      "centroid-pricing",
		}),

		DB:    db.New(),
		Cache: cache.New(),
	}

	// Add logger middleware to log all requests
	server.Use(logger.New(logger.Config{
		Format:     "${time} | ${status} | ${latency} | ${method} | ${path}\n",
		TimeFormat: "2006-01-02 15:04:05",
	}))

	return server
}
