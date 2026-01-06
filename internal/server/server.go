package server

import (
	"github.com/gofiber/fiber/v2"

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

	return server
}
