package server

import (
	"github.com/gofiber/fiber/v2"

	pricingDatabase "centroid-pricing/internal/database/pricing"
	tradingDatabase "centroid-pricing/internal/database/trading"
)

type FiberServer struct {
	*fiber.App

	price_db pricingDatabase.Service
	trade_db tradingDatabase.Service
}

func New() *FiberServer {
	server := &FiberServer{
		App: fiber.New(fiber.Config{
			ServerHeader: "centroid-pricing",
			AppName:      "centroid-pricing",
		}),

		price_db: pricingDatabase.New(),
		trade_db: tradingDatabase.New(),
	}

	return server
}
