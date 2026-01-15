package server

import (
	"centroid-pricing/internal/models"
	utils "centroid-pricing/internal/utility"
	"context"

	"github.com/gofiber/fiber/v2"
)

// GetSymbolCategories godoc
// @Summary      List all symbol categories
// @Description  Returns all symbol categories from cache or database
// @Tags         symbol-categories
// @Produce      json
// @Success      200  {array}   models.SymbolCategory
// @Failure      500  {object}  map[string]string
// @Router       /api/symbol-categories [get]
func (s *FiberServer) GetSymbolCategories(c *fiber.Ctx) error {
	ctx := context.Background()

	// Try cache first
	if cached := s.Cache.GetAllSymbolCategories(ctx); cached != nil {
		return c.JSON(cached)
	}

	res, err := s.DB.GetSymbolCategories()
	if err != nil {
		return utils.DBError(c, err)
	}

	// Populate cache for next time
	_ = s.Cache.SetAllSymbolCategories(ctx, res)

	return c.JSON(res)
}

// GetSymbolCategoryByID godoc
// @Summary      Get symbol category by ID
// @Description  Returns a single symbol category by its ID
// @Tags         symbol-categories
// @Produce      json
// @Param        symbol_category_id  path      int  true  "Symbol Category ID"
// @Success      200                 {object}  models.SymbolCategory
// @Failure      400                 {object}  map[string]string
// @Failure      500                 {object}  map[string]string
// @Router       /api/symbol-categories/{symbol_category_id} [get]
func (s *FiberServer) GetSymbolCategoryByID(c *fiber.Ctx) error {
	id, err := utils.ParseIntParam(c, "symbol_category_id")
	if err != nil {
		return utils.PathParamError(c, err)
	}

	ctx := context.Background()

	// Try cache first
	if cached := s.Cache.GetSymbolCategoryByID(ctx, id); cached != nil {
		return c.JSON(cached)
	}

	res, err := s.DB.GetSymbolCategoryByID(id)
	if err != nil {
		return utils.DBError(c, err)
	}

	// Populate cache for next time
	_ = s.Cache.SetSymbolCategory(ctx, res)

	return c.JSON(res)
}

// Ensure models package is imported for swagger
var _ models.SymbolCategory
