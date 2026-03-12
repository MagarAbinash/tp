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
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Security     Bearer
// @Router       /api/symbol-categories [get]
func (s *FiberServer) GetSymbolCategories(c *fiber.Ctx) error {
	ctx := context.Background()

	// Try cache first
	if cached := s.Cache.GetAllSymbolCategories(ctx); cached != nil {
		return c.JSON(cached)
	}

	res, err := s.cacheAllSymbolCategories(c.Context())
	if err != nil {
		return utils.DBError(c, err)
	}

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
// @Failure      401                 {object}  map[string]string
// @Failure      500                 {object}  map[string]string
// @Security     Bearer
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

// AddSymbolCategory godoc
// @Summary      Add a symbol category
// @Description  Adds a new symbol category (admin only)
// @Tags         symbol-categories
// @Produce      json
// @Param        category  body      models.SymbolCategory  true  "Symbol Category"
// @Success      200       {object}  models.SymbolCategory
// @Failure      400       {object}  map[string]string
// @Failure      401       {object}  map[string]string
// @Failure      403       {object}  map[string]string
// @Failure      500       {object}  map[string]string
// @Security     Bearer
// @Router       /api/symbol-categories [post]
func (s *FiberServer) AddSymbolCategory(c *fiber.Ctx) error {
	var category models.SymbolCategory
	if err := c.BodyParser(&category); err != nil {
		return utils.BodyParserError(c, err)
	}

	res, err := s.DB.CreateSymbolCategories(category)
	if err != nil {
		return utils.DBError(c, err)
	}

	_, _ = s.cacheAllSymbolCategories(c.Context())

	return c.JSON(res)
}

// UpdateSymbolCategory godoc
// @Summary      Update a symbol category
// @Description  Updates an existing symbol category (admin only)
// @Tags         symbol-categories
// @Produce      json
// @Param        category  body      models.SymbolCategory  true  "Symbol Category"
// @Success      200       {object}  models.SymbolCategory
// @Failure      400       {object}  map[string]string
// @Failure      401       {object}  map[string]string
// @Failure      403       {object}  map[string]string
// @Failure      500       {object}  map[string]string
// @Security     Bearer
// @Router       /api/symbol-categories/{symbol_category_id} [put]
func (s *FiberServer) UpdateSymbolCategory(c *fiber.Ctx) error {
	var category models.SymbolCategory
	if err := c.BodyParser(&category); err != nil {
		return utils.BodyParserError(c, err)
	}

	res, err := s.DB.UpdateSymbolCategories(category)
	if err != nil {
		return utils.DBError(c, err)
	}

	_, _ = s.cacheAllSymbolCategories(c.Context())
	_, _ = s.cacheAllSymbols(c.Context())

	return c.JSON(res)
}

// DeleteSymbolCategory godoc
// @Summary Delete a symbol category
// @Description Deletes a symbol category by ID (admin only)
// @Tags symbol-categories
// @Accept json
// @Produce json
// @Param symbol_category_id path int true "Symbol Category ID"
// @Success 200 {object} models.SymbolCategory
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security Bearer
// @Router /api/symbol-categories/{symbol_category_id} [delete]
func (s *FiberServer) DeleteSymbolCategory(c *fiber.Ctx) error {
	id, err := utils.ParseIntParam(c, "symbol_category_id")
	if err != nil {
		return utils.PathParamError(c, err)
	}

	res, err := s.DB.ArchiveSymbolCategories(id)
	if err != nil {
		return utils.DBError(c, err)
	}

	_, _ = s.cacheAllSymbolCategories(c.Context())

	return c.JSON(res)
}

// Ensure models package is imported for swagger
var _ models.SymbolCategory

func (s *FiberServer) cacheAllSymbolCategories(ctx context.Context) ([]models.SymbolCategory, error) {
	res, err := s.DB.GetSymbolCategories()
	if err != nil {
		return nil, err
	}

	err = s.Cache.RefreshSymbolCategories(ctx, res)
	if err != nil {
		return nil, err
	}

	return res, nil
}
