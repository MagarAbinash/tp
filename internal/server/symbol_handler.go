package server

import (
	"context"

	"centroid-pricing/internal/models"
	utils "centroid-pricing/internal/utility"

	"github.com/gofiber/fiber/v2"
)

// GetSymbols godoc
// @Summary      List all symbols
// @Description  Returns all trading symbols from cache or database
// @Tags         symbols
// @Produce      json
// @Success      200  {array}   models.Symbol
// @Failure      500  {object}  map[string]string
// @Router       /api/symbols [get]
func (s *FiberServer) GetSymbols(c *fiber.Ctx) error {
	ctx := context.Background()

	// Try cache first
	if cached := s.Cache.GetAllSymbols(ctx); cached != nil {
		return c.JSON(cached)
	}

	// Cache miss - fetch from DB
	res, err := s.DB.GetSymbols()
	if err != nil {
		return utils.DBError(c, err)
	}

	// Populate cache for next time
	_ = s.Cache.SetAllSymbols(ctx, res)

	return c.JSON(res)
}

// GetSymbolByID godoc
// @Summary      Get symbol by ID
// @Description  Returns a single symbol by its ID
// @Tags         symbols
// @Produce      json
// @Param        symbol_id  path      int  true  "Symbol ID"
// @Success      200        {object}  models.Symbol
// @Failure      400        {object}  map[string]string
// @Failure      500        {object}  map[string]string
// @Router       /api/symbols/{symbol_id} [get]
func (s *FiberServer) GetSymbolByID(c *fiber.Ctx) error {
	id, err := utils.ParseIntParam(c, "symbol_id")
	if err != nil {
		return utils.PathParamError(c, err)
	}

	ctx := context.Background()

	// Try cache first
	if cached := s.Cache.GetSymbolByID(ctx, id); cached != nil {
		return c.JSON(cached)
	}

	// Cache miss - fetch from DB
	res, err := s.DB.GetSymbolByID(id)
	if err != nil {
		return utils.DBError(c, err)
	}

	// Populate cache for next time
	_ = s.Cache.SetSymbol(ctx, res)

	return c.JSON(res)
}

// Ensure models package is imported for swagger
var _ models.Symbol

// GetCategorySymbols godoc
// @Summary      Get symbols by category ID
// @Description  Returns all symbols in a specific category
// @Tags         symbols
// @Produce      json
// @Param        category_id  path      int  true  "Category ID"
// @Success      200        {object}  models.Symbol
// @Failure      400        {object}  map[string]string
// @Failure      500        {object}  map[string]string
// @Router       /api/symbols/category/{category_id} [get]
func (s *FiberServer) GetCategorySymbols(c *fiber.Ctx) error {
	categoryID, err := utils.ParseIntParam(c, "category_id")
	if err != nil {
		return utils.PathParamError(c, err)
	}

	// Cache miss - fetch from DB
	res, err := s.DB.GetCategorySymbols(categoryID)
	if err != nil {
		return utils.DBError(c, err)
	}

	return c.JSON(res)
}
