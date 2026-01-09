package server

import (
	"centroid-pricing/internal/ws"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"

	"github.com/gofiber/contrib/websocket"
)

func (s *FiberServer) RegisterFiberRoutes(hub *ws.Hub, handlers *ws.SubscriptionHandlers) {
	// Apply CORS middleware
	s.App.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS,PATCH",
		AllowHeaders:     "Accept,Authorization,Content-Type",
		AllowCredentials: false, // credentials require explicit origins
		MaxAge:           300,
	}))

	s.App.Get("/", s.HelloWorldHandler)

	s.App.Get("/health", s.HealthHandler)
	s.App.Get("/health/cache", s.CacheHealthHandler)

	//protectedWS := s.App.Group("/ws", middleware.WebSocketAuthMiddleware())
	s.App.Get("/ws", websocket.New(ws.ServeWS(hub, handlers, s.Cache)))

	// protected := s.App.Group("/api", middleware.AuthMiddleware())
	protected := s.App.Group("/api")

	// Symbol Category Routes
	protected.Get("/symbol-categories", s.GetSymbolCategories)
	protected.Get("/symbol-categories/:symbol_category_id", s.GetSymbolCategoryByID)

	// Symbol Routes
	protected.Get("/symbols", s.GetSymbols)
	protected.Get("/symbols/:symbol_id", s.GetSymbolByID)

}

func (s *FiberServer) HelloWorldHandler(c *fiber.Ctx) error {
	env := os.Getenv("APP_ENV")
	resp := fiber.Map{
		"message": "Hello, From Pricing!!!",
		"env":     env,
	}

	return c.JSON(resp)
}

func (s *FiberServer) HealthHandler(c *fiber.Ctx) error {
	res := s.DB.Health()
	return c.JSON(res)
}

func (s *FiberServer) CacheHealthHandler(c *fiber.Ctx) error {
	res := s.Cache.Health()
	if res["status"] == "down" {
		return c.Status(fiber.StatusServiceUnavailable).JSON(res)
	}
	return c.JSON(res)
}
