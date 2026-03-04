package ws

import (
	"centroid-pricing/internal/models"
	utils "centroid-pricing/internal/utility"
	// utils "centroid-pricing/internal/utility"
)

// AdjustPrice applies account-specific markup and commission to tick data.
// It returns a new TickDataEnriched with adjusted prices.
//
// Price adjustments:
//   - Bid = RawBid - Markup (worse for buyer)
//   - Ask = RawAsk + Markup (worse for seller)
//   - Spread = (AdjustedAsk - AdjustedBid) + 2×Commission
func AdjustPrice(tick models.TickDataEnriched, params *models.ResolvedAccountParams, sym *models.Symbol) models.TickDataEnriched {
	if params == nil {
		return tick
	}

	adjusted := tick

	// Apply markup: Bid decreases, Ask increases (widens spread)
	if !params.Markup.IsZero() {
		// no need to udpate bid
		// adjusted.Bid = tick.Bid.Sub(params.Markup)
		// adjusted.Ask = tick.Ask.Add(params.Markup)

		// adjusted.Bid = tick.Bid.Add(params.Markup.Mul(factor))
		// adjusted.Ask = tick.Ask.Add(params.Markup.Mul(factor)) // 0.71186 + 10 * 10^-5 = 0.71186 + 0.0001 = 0.71196
		// adjusted.Bid = adjusted.Bid.RoundBank(int32(sym.Digit))
		// adjusted.Ask = adjusted.Ask.RoundBank(int32(sym.Digit))

		// if tick.ID == 55 && params.AccountID == 33 {
		// 	utils.LogDebug("[Calculation] symbolID: %v, factor: %v, actual Ask: %v, adjusted Ask: %v, markup: %v, digit: %v", tick.ID, factor, tick.Ask, adjusted.Ask, params.Markup, sym.Digit)
		// }

		// markup
		factor := sym.PipSize // 0.1 or 0.01 or 0.001
		markupPrice := params.Markup.Mul(factor)
		adjusted.Ask = adjusted.Ask.Add(markupPrice)
		if params.AccountID == 43 && tick.ID == 55 {
			utils.LogDebug("[Calculation] symbolID: %v, factor: %v, actual Ask: %v, adjusted Ask: %v, markup: %v, digit: %v", tick.ID, factor, tick.Ask, adjusted.Ask, params.Markup, sym.Digit)
		}
	}

	// Recalculate spread with commission
	// Spread = (Ask - Bid) + 2×Commission
	// The commission is applied on both sides (buy and sell)
	// newSpread := adjusted.Ask.Sub(adjusted.Bid)
	// if !params.Commission.IsZero() {
	// 	newSpread = newSpread.Add(params.Commission.Mul(decimal.NewFromInt(2)))
	// }
	// adjusted.Spread = newSpread

	// Recalculate LastPrice as midpoint of adjusted bid/ask
	// if !adjusted.Ask.IsZero() && !adjusted.Bid.IsZero() {
	// 	adjusted.LastPrice = adjusted.Bid.Add(adjusted.Ask).Div(decimal.NewFromInt(2))
	// }

	return adjusted
}
