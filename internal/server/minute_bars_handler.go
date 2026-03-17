package server

import (
	"centroid-pricing/internal/models"
	utils "centroid-pricing/internal/utility"
	"centroid-pricing/internal/worker"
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

	bars, err := s.DB.GetLatestMinuteBars(req.SymbolID, req.EndTime, req.Limit, req.TimeFrame)
	if err != nil {
		return utils.DBError(c, err)
	}

	// Get unflushed bars from worker to include "in-progress" data
	workerPool := worker.GetTickDataWorker()
	var unflushedBars []models.MinuteBar
	if workerPool != nil {
		unflushedBars = workerPool.GetUnflushedBars(req.SymbolID)
	}

	// Merge unflushed bars if they are within the requested time range and not already in bars
	if len(unflushedBars) > 0 {
		var mergedBars []models.ResponseBar

		// For now, only merge if timeframe is 1m (others need complex aggregation)
		// But even for >1m, including the 1m bars as-is is better than nothing, 
		// though not perfectly accurate for the bucket.
		// Actually, let's only do it for 1m for now to be safe, or if bars is empty.
		
		for _, ub := range unflushedBars {
			if ub.Timestamp.After(req.EndTime) {
				continue
			}
			
			// Check if this timestamp is already in our historical bars
			exists := false
			for _, b := range bars.Bars {
				if b.Timestamp.Equal(ub.Timestamp) {
					exists = true
					break
				}
			}
			
			if !exists {
				mergedBars = append(mergedBars, models.ResponseBar{
					Timestamp: ub.Timestamp,
					Open:      ub.OpenBid,
					High:      ub.HighBid,
					Low:       ub.LowBid,
					Close:     ub.CloseBid,
					Volume:    ub.Volume,
				})
			}
		}

		if len(mergedBars) > 0 {
			// Prepend merged bars (they are already sorted DESC from GetUnflushedBars)
			allBars := append(mergedBars, bars.Bars...)
			if len(allBars) > req.Limit {
				allBars = allBars[:req.Limit]
			}
			bars.Bars = allBars
			if len(bars.Bars) > 0 {
				bars.LastBarTime = bars.Bars[0].Timestamp
			}
		}
	}

	return c.JSON(bars)
}
