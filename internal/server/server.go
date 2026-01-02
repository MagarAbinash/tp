package server

import (
	"github.com/gofiber/fiber/v2"

	db "centroid-pricing/internal/database"
)

type FiberServer struct {
	*fiber.App

	db db.Service
}

func New() *FiberServer {
	server := &FiberServer{
		App: fiber.New(fiber.Config{
			ServerHeader: "centroid-pricing",
			AppName:      "centroid-pricing",
		}),

		db: db.New(),
	}

	return server
}
