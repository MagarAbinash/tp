package server

import (
	utils "centroid-pricing/internal/utility"
	"context"

	"github.com/gofiber/fiber/v2"
)

// Symbol Category handler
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
