package server

import (
	"centroid-pricing/internal/models"
	utils "centroid-pricing/internal/utility"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// GetMinuteBarsHistory godoc
// @Summary      Get minute bars history
// @Description  Returns historical minute bar data for a specific symbol
// @Tags         symbols
// @Accept       json
// @Produce      json
// @Param        symbol_id  path      int                true  "Symbol ID"
// @Param        request    body      models.RequestBar  true  "Request parameters"
// @Success      200        {object}  models.MinuteBarResponse
// @Failure      400        {object}  map[string]string
// @Failure      401        {object}  map[string]string
// @Failure      500        {object}  map[string]string
// @Security     Bearer
// @Router       /api/symbols/{symbol_id}/history [post]
func (s *FiberServer) GetMinuteBarsHistory(c *fiber.Ctx) error {
	var req models.RequestBar
	if err := c.BodyParser(&req); err != nil {
		return utils.BodyParserError(c, err)
	}

	if err := req.Validate(); err != nil {
		return utils.ValidationError(c, err)
	}

	symbol := s.Cache.GetSymbolByID(c.Context(), req.SymbolID)
	if symbol == nil {
		return utils.DBError(c, fmt.Errorf("symbol not found"))
	}

	sym := strings.Split(symbol.Symbol, ".")[0]
	sym = strings.Split(sym, "_")[0]
	bars, err := s.SymbolHistoryService.GetSymbolMinuteBars(c.Context(), sym, req)
	if err != nil {
		return utils.DBError(c, err)
	}

	return c.JSON(bars)
}
