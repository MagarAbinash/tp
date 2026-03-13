package server

import (
	"centroid-pricing/internal/server/middleware"
	"centroid-pricing/internal/ws"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/swagger"

	"github.com/gofiber/contrib/websocket"
)

func (s *FiberServer) RegisterFiberRoutes(hub *ws.Hub) {
	// Apply CORS middleware``
	s.App.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS,PATCH",
		AllowHeaders:     "Accept,Authorization,Content-Type",
		AllowCredentials: false, // credentials require explicit origins
		MaxAge:           300,
	}))

	// Roles and Self Account middleware
	// Needed for the symbol data updates for params
	var (
		adminOnly = middleware.RoleMiddleware("admin", "super admin")
		// internal  = middleware.InternalOnly()
	)

	if os.Getenv("APP_ENV") == "local" || os.Getenv("APP_ENV") == "dev" {
		// Swagger documentation route
		s.App.Get("/swagger/*", swagger.HandlerDefault)
	}

	s.App.Get("/", s.HelloWorldHandler)

	s.App.Get("/health", s.HealthHandler)
	s.App.Get("/health/cache", s.CacheHealthHandler)

	protectedWS := s.App.Group("/ws", middleware.WebSocketAuthMiddleware())
	protectedWS.Get("/", websocket.New(ws.ServeWS(hub)))

	protected := s.App.Group("/api")
	protected.Use(middleware.APIAuthMiddleware())

	// Symbol Category Routes
	protected.Get("/symbol-categories", s.GetSymbolCategories)
	protected.Get("/symbol-categories/:symbol_category_id", s.GetSymbolCategoryByID)
	protected.Post("/symbol-categories", adminOnly, s.AddSymbolCategory)
	protected.Put("/symbol-categories/:symbol_category_id", adminOnly, s.UpdateSymbolCategory)
	protected.Delete("/symbol-categories/:symbol_category_id", adminOnly, s.DeleteSymbolCategory)
	protected.Post("/symbol-categories/add-symbol", adminOnly, s.AddSymbolToCategory)
	protected.Delete("/symbol-categories/:symbol_category_id/delete-symbol", adminOnly, s.DeleteSymbolFromCategory)

	// Symbol Routes
	protected.Get("/symbols", s.GetSymbols)
	protected.Get("/symbols/category/:category_id", s.GetCategorySymbols)
	protected.Get("/symbols/:symbol_id", s.GetSymbolByID)

	// Admin Symbol Routes
	protected.Get("/admin/symbols", adminOnly, s.GetAdminSymbols)
	protected.Get("/admin/symbols/category/:category_id", adminOnly, s.GetAdminCategorySymbols)
	protected.Get("/admin/symbols/:symbol_id", adminOnly, s.GetAdminSymbolByID)
	protected.Post("/admin/symbols/:symbol_id/parameter", adminOnly, s.AddSymbolParameter)
	protected.Put("/admin/symbols/:symbol_id", adminOnly, s.UpdateAdminSymbol)
	protected.Delete("/admin/symbols/:symbol_id/parameters/:symbol_parameter_id", adminOnly, s.DeleteSymbolParam)

	// Minute Bar Routes
	protected.Post("/symbols/:symbol_id/history", s.GetMinuteBarsHistory)
}

// HelloWorldHandler godoc
// @Summary      Hello World
// @Description  Returns a simple hello message with environment info
// @Tags         general
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       / [get]
func (s *FiberServer) HelloWorldHandler(c *fiber.Ctx) error {
	env := os.Getenv("APP_ENV")
	resp := fiber.Map{
		"message": "Hello, From Pricing!!!",
		"env":     env,
	}

	return c.JSON(resp)
}

// HealthHandler godoc
// @Summary      Database Health Check
// @Description  Returns the health status of the database connection
// @Tags         health
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /health [get]
func (s *FiberServer) HealthHandler(c *fiber.Ctx) error {
	res := s.DB.Health()
	return c.JSON(res)
}

// CacheHealthHandler godoc
// @Summary      Cache Health Check
// @Description  Returns the health status of the Redis cache connection
// @Tags         health
// @Produce      json
// @Success      200  {object}  map[string]string
// @Failure      503  {object}  map[string]string
// @Router       /health/cache [get]
func (s *FiberServer) CacheHealthHandler(c *fiber.Ctx) error {
	res := s.Cache.Health()
	if res["status"] == "down" {
		return c.Status(fiber.StatusServiceUnavailable).JSON(res)
	}
	return c.JSON(res)
}
