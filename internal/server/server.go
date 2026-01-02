package server

import (
	"github.com/gofiber/fiber/v2"

	"centroid-pricing/internal/cache"
	db "centroid-pricing/internal/database"
)

type FiberServer struct {
	*fiber.App

	db    db.Service
	cache cache.Service
}

func New() *FiberServer {
	server := &FiberServer{
		App: fiber.New(fiber.Config{
			ServerHeader: "centroid-pricing",
			AppName:      "centroid-pricing",
		}),

		db:    db.New(),
		cache: cache.New(),
	}

	return server
}
