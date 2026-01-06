package server

import (
	utils "centroid-pricing/internal/utility"

	"github.com/gofiber/fiber/v2"
)

// Symbol Category handler
func (s *FiberServer) GetSymbolCategories(c *fiber.Ctx) error {
	res, err := s.DB.GetSymbolCategories()
	if err != nil {
		return utils.DBError(c, err)
	}
	return c.JSON(res)
}

func (s *FiberServer) GetSymbolCategoryByID(c *fiber.Ctx) error {
	id, err := utils.ParseIntParam(c, "symbol_category_id")
	if err != nil {
		return utils.PathParamError(c, err)
	}

	res, err := s.DB.GetSymbolCategoryByID(id)
	if err != nil {
		return utils.DBError(c, err)
	}
	return c.JSON(res)
}

// Symbol Handler
func (s *FiberServer) GetSymbols(c *fiber.Ctx) error {
	res, err := s.DB.GetSymbols()
	if err != nil {
		return utils.DBError(c, err)
	}
	return c.JSON(res)
}

func (s *FiberServer) GetSymbolByID(c *fiber.Ctx) error {
	id, err := utils.ParseIntParam(c, "symbol_id")
	if err != nil {
		return utils.PathParamError(c, err)
	}

	res, err := s.DB.GetSymbolByID(id)
	if err != nil {
		return utils.DBError(c, err)
	}
	return c.JSON(res)
}
