package server

import (
	"github.com/gofiber/fiber/v2"

	"centroid-pricing/internal/database"
)

type FiberServer struct {
	*fiber.App

	db database.Service
}

func New() *FiberServer {
	server := &FiberServer{
		App: fiber.New(fiber.Config{
			ServerHeader: "centroid-pricing",
			AppName:      "centroid-pricing",
		}),

		db: database.New(),
	}

	return server
}
