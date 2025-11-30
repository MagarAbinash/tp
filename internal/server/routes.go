package server

import (
	"centroid-pricing/internal/server/middleware"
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

	s.App.Get("/health", s.healthHandler)

	protectedWS := s.App.Group("/ws", middleware.WebSocketAuthMiddleware())
	protectedWS.Get("/websocket", websocket.New(ws.ServeWS(hub, handlers)))

}

func (s *FiberServer) HelloWorldHandler(c *fiber.Ctx) error {
	env := os.Getenv("APP_ENV")
	resp := fiber.Map{
		"message": "Hello, From Pricing!!!",
		"env":     env,
	}

	return c.JSON(resp)
}

func (s *FiberServer) healthHandler(c *fiber.Ctx) error {
	res := s.db.Health()
	return c.JSON(res)
}
