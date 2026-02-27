package server

import (
	"context"

	"centroid-pricing/internal/models"
	utils "centroid-pricing/internal/utility"

	"github.com/gofiber/fiber/v2"
	"github.com/shopspring/decimal"
)

// GetSymbols godoc
// @Summary      List all symbols
// @Description  Returns all trading symbols from cache or database
// @Tags         symbols
// @Produce      json
// @Param        account_id  query      int  false  "Account ID"
// @Success      200  {array}   models.Symbol
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Security     Bearer
// @Router       /api/symbols [get]
func (s *FiberServer) GetSymbols(c *fiber.Ctx) error {
	ctx := c.Context()

	// Try cache first
	symbols := s.Cache.GetAllSymbols(ctx)
	if symbols == nil {
		res, err := s.cacheAllSymbols(c.Context())
		if err != nil {
			return utils.DBError(c, err)
		}
		symbols = res
	}

	accountID := utils.QueryIntPtr(c, "account_id")
	if accountID == nil {
		utils.LogInfo("account_id is nil sending all symbol.")
		return c.JSON(symbols)
	}

	account := s.Cache.GetAccount(ctx, *accountID)
	if account == nil {
		utils.LogInfo("account not found sending all symbol.")
		return c.JSON(symbols)
	}

	symbolGroup := s.Cache.GetAccountSymbolGroup(ctx, account.GroupID)
	if len(symbolGroup) == 0 {
		utils.LogInfo("symbol group not found sending all symbol.")
		return c.JSON(symbols)
	}

	var finalSymbols []models.Symbol
	for _, v := range symbolGroup {
		symbol := s.Cache.GetSymbolByID(ctx, v.SymbolID)
		if symbol != nil {
			if v.Markup.GreaterThan(decimal.Zero) {
				symbol.Markup = "floating"
			} else {
				symbol.Markup = "raw"
			}
			symbol.Commission = v.Commission
			symbol.LongSwap = v.LongSwap
			symbol.ShortSwap = v.ShortSwap
			finalSymbols = append(finalSymbols, *symbol)
		}
	}

	return c.JSON(finalSymbols)
}

// GetSymbolByID godoc
// @Summary      Get symbol by ID
// @Description  Returns a single symbol by its ID
// @Tags         symbols
// @Produce      json
// @Param        symbol_id  path      int  true  "Symbol ID"
// @Success      200        {object}  models.Symbol
// @Failure      400        {object}  map[string]string
// @Failure      401        {object}  map[string]string
// @Failure      500        {object}  map[string]string
// @Security     Bearer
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
// @Failure      401        {object}  map[string]string
// @Failure      500        {object}  map[string]string
// @Security     Bearer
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

// =================
// Admin Symbols
// =================

// GetAdminSymbols godoc
// @Summary      Get all symbols (admin)
// @Description  Returns all trading symbols from cache or database (admin only)
// @Tags         admin-symbols
// @Produce      json
// @Success      200  {array}   models.SymbolAdmin
// @Failure      400        {object}  map[string]string
// @Failure      401        {object}  map[string]string
// @Failure      403        {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Security     Bearer
// @Router       /api/admin/symbols [get]
func (s *FiberServer) GetAdminSymbols(c *fiber.Ctx) error {
	res, err := s.DB.GetAdminSymbols()
	if err != nil {
		return utils.DBError(c, err)
	}
	return c.JSON(res)
}

// GetAdminSymbolByID godoc
// @Summary      Get symbol by ID (admin)
// @Description  Returns a single symbol by its ID (admin only)
// @Tags         admin-symbols
// @Produce      json
// @Param        symbol_id  path      int  true  "Symbol ID"
// @Success      200        {object}  models.SymbolAdmin
// @Failure      400        {object}  map[string]string
// @Failure      401        {object}  map[string]string
// @Failure      403        {object}  map[string]string
// @Failure      500        {object}  map[string]string
// @Security     Bearer
// @Router       /api/admin/symbols/{symbol_id} [get]
func (s *FiberServer) GetAdminSymbolByID(c *fiber.Ctx) error {
	id, err := utils.ParseIntParam(c, "symbol_id")
	if err != nil {
		return utils.PathParamError(c, err)
	}

	res, err := s.DB.GetAdminSymbolByID(id)
	if err != nil {
		return utils.DBError(c, err)
	}
	return c.JSON(res)
}

// GetAdminCategorySymbols godoc
// @Summary      Get symbols by category ID (admin)
// @Description  Returns all symbols in a specific category (admin only)
// @Tags         admin-symbols
// @Produce      json
// @Param        category_id  path      int  true  "Category ID"
// @Success      200        {object}  models.SymbolAdmin
// @Failure      400        {object}  map[string]string
// @Failure      401        {object}  map[string]string
// @Failure      403        {object}  map[string]string
// @Failure      500        {object}  map[string]string
// @Security     Bearer
// @Router       /api/admin/symbols/category/{category_id} [get]
func (s *FiberServer) GetAdminCategorySymbols(c *fiber.Ctx) error {
	categoryID, err := utils.ParseIntParam(c, "category_id")
	if err != nil {
		return utils.PathParamError(c, err)
	}

	res, err := s.DB.GetAdminCategorySymbols(categoryID)
	if err != nil {
		return utils.DBError(c, err)
	}
	return c.JSON(res)
}

// AddSymbolParameter godoc
// @Summary      Add a symbol parameter
// @Description  Adds a new symbol parameter (admin only)
// @Tags         admin-symbols
// @Produce      json
// @Param        symbol_id  path      int  true  "Symbol ID"
// @Param        symbol  body      models.SymbolAdmin  true  "Symbol"
// @Success      200       {object}  models.SymbolAdmin
// @Failure      400       {object}  map[string]string
// @Failure      401       {object}  map[string]string
// @Failure      403       {object}  map[string]string
// @Failure      500       {object}  map[string]string
// @Security     Bearer
// @Router       /api/admin/symbols/{symbol_id}/parameter [post]
func (s *FiberServer) AddSymbolParameter(c *fiber.Ctx) error {
	var symbol models.SymbolAdmin
	if err := c.BodyParser(&symbol); err != nil {
		return utils.BodyParserError(c, err)
	}

	res, err := s.DB.AddSymbolParameter(symbol)
	if err != nil {
		return utils.DBError(c, err)
	}
	return c.JSON(res)
}

// DeleteSymbolParam godoc
// @Summary      Delete a symbol parameter
// @Description  Deletes a symbol parameter by ID (admin only)
// @Tags         admin-symbols
// @Produce      json
// @Param        symbol_id  path      int  true  "Symbol ID"
// @Param        symbol_parameter_id  path      int  true  "Symbol Parameter ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      403  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Security     Bearer
// @Router       /api/admin/symbols/{symbol_id}/parameters/{symbol_parameter_id} [delete]
func (s *FiberServer) DeleteSymbolParam(c *fiber.Ctx) error {
	id, err := utils.ParseIntParam(c, "symbol_parameter_id")
	if err != nil {
		return utils.PathParamError(c, err)
	}

	err = s.DB.DeleteSymbolParam(id)
	if err != nil {
		return utils.DBError(c, err)
	}
	return c.JSON(fiber.Map{"message": "Symbol parameter deleted successfully"})
}

// AddSymbolToCategory godoc
// @Summary      Add a symbol to category
// @Description  Adds a new symbol to a category (admin only)
// @Tags         symbol-categories
// @Produce      json
// @Param        symbol  body      []models.SymbolAdmin  true  "Symbol"
// @Success      200       {object}  []models.SymbolAdmin
// @Failure      400       {object}  map[string]string
// @Failure      401       {object}  map[string]string
// @Failure      403       {object}  map[string]string
// @Failure      500       {object}  map[string]string
// @Security     Bearer
// @Router       /api/symbol-categories/add-symbol [post]
func (s *FiberServer) AddSymbolToCategory(c *fiber.Ctx) error {
	var symbols []models.SymbolAdmin
	if err := c.BodyParser(&symbols); err != nil {
		return utils.BodyParserError(c, err)
	}

	res, err := s.DB.AddSymbolToCategory(symbols)
	if err != nil {
		return utils.DBError(c, err)
	}

	_, _ = s.cacheAllSymbols(c.Context())
	return c.JSON(res)
}

type SymbolIDs []int

// DeleteSymbolFromCategory godoc
// @Summary      Delete a symbol from category
// @Description  Deletes a symbol from a category (admin only)
// @Tags         symbol-categories
// @Produce      json
// @Param        symbol_category_id  path      int  true  "Symbol Category ID"
// @Param        symbol_ids  body      SymbolIDs  true  "Symbol IDs"
// @Success      200       {object}  map[string]string
// @Failure      400       {object}  map[string]string
// @Failure      401       {object}  map[string]string
// @Failure      403       {object}  map[string]string
// @Failure      500       {object}  map[string]string
// @Security     Bearer
// @Router       /api/symbol-categories/:symbol_category_id/delete-symbol [delete]
func (s *FiberServer) DeleteSymbolFromCategory(c *fiber.Ctx) error {
	var symbolIDs SymbolIDs
	if err := c.BodyParser(&symbolIDs); err != nil {
		return utils.BodyParserError(c, err)
	}

	categoryID, err := utils.ParseIntParam(c, "symbol_category_id")
	if err != nil {
		return utils.PathParamError(c, err)
	}

	err = s.DB.DeleteSymbolFromCategory(symbolIDs, categoryID)
	if err != nil {
		return utils.DBError(c, err)
	}

	_, _ = s.cacheAllSymbols(c.Context())
	return c.JSON(fiber.Map{"message": "Symbol deleted successfully"})
}

// UpdateAdminSymbol godoc
// @Summary      Update a symbol (admin)
// @Description  Updates a symbol (admin only)
// @Tags         admin-symbols
// @Produce      json
// @Param        symbol  body      models.SymbolAdmin  true  "Symbol"
// @Success      200       {object}  models.SymbolAdmin
// @Failure      400       {object}  map[string]string
// @Failure      401       {object}  map[string]string
// @Failure      403       {object}  map[string]string
// @Failure      500       {object}  map[string]string
// @Security     Bearer
// @Router       /api/admin/symbols/{symbol_id} [put]
func (s *FiberServer) UpdateAdminSymbol(c *fiber.Ctx) error {
	var symbol models.SymbolAdmin
	if err := c.BodyParser(&symbol); err != nil {
		return utils.BodyParserError(c, err)
	}

	res, err := s.DB.UpdateAdminSymbol(symbol)
	if err != nil {
		return utils.DBError(c, err)
	}

	_, _ = s.cacheAllSymbols(c.Context())
	return c.JSON(res)
}

func (s *FiberServer) cacheAllSymbols(ctx context.Context) ([]models.Symbol, error) {
	// Cache miss - fetch from DB
	res, err := s.DB.GetSymbols()
	if err != nil {
		return nil, err
	}

	// Populate cache for next time
	err = s.Cache.RefreshSymbols(ctx, res)
	if err != nil {
		return nil, err
	}

	return res, nil
}
