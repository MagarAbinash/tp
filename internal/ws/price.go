package ws

import (
	"centroid-pricing/internal/models"
	utils "centroid-pricing/internal/utility"

	"github.com/shopspring/decimal"
)

// AdjustPrice applies account-specific markup and commission to tick data.
// It returns a new TickDataEnriched with adjusted prices.
//
// Price adjustments:
//   - Bid = RawBid - Markup (worse for buyer)
//   - Ask = RawAsk + Markup (worse for seller)
//   - Spread = (AdjustedAsk - AdjustedBid) + 2×Commission
func AdjustPrice(tick models.TickDataEnriched, params *models.ResolvedAccountParams) models.TickDataEnriched {
	if params == nil {
		return tick
	}

	adjusted := tick

	// Apply markup: Bid decreases, Ask increases (widens spread)
	if !params.Markup.IsZero() {
		// no need to udpate bid
		// adjusted.Bid = tick.Bid.Sub(params.Markup)
		utils.LogInfo("symbol: %s\naccount %#v", adjusted.Symbol, params)
		utils.LogInfo("ask: %s", adjusted.Ask)
		adjusted.Ask = tick.Ask.Add(params.Markup)
		utils.LogInfo("adjusted ask: %s", adjusted.Ask)
	}

	// Recalculate spread with commission
	// Spread = (Ask - Bid) + 2×Commission
	// The commission is applied on both sides (buy and sell)
	newSpread := adjusted.Ask.Sub(adjusted.Bid)
	if !params.Commission.IsZero() {
		newSpread = newSpread.Add(params.Commission.Mul(decimal.NewFromInt(2)))
	}
	// adjusted.Spread = newSpread

	// Recalculate LastPrice as midpoint of adjusted bid/ask
	// if !adjusted.Ask.IsZero() && !adjusted.Bid.IsZero() {
	// 	adjusted.LastPrice = adjusted.Bid.Add(adjusted.Ask).Div(decimal.NewFromInt(2))
	// }

	return adjusted
}
