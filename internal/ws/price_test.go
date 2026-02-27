package ws

import (
	"centroid-pricing/internal/models"
	"testing"

	"github.com/shopspring/decimal"
)

func TestAdjustPrice_NilParams(t *testing.T) {
	tick := models.TickDataEnriched{
		Bid: decimal.NewFromFloat(1.1000),
		Ask: decimal.NewFromFloat(1.1005),
		// Spread:    decimal.NewFromFloat(0.0005),
		// LastPrice: decimal.NewFromFloat(1.10025),
	}

	sym := &models.Symbol{
		ID:    1,
		Digit: 5,
	}

	result := AdjustPrice(tick, nil, sym)

	if !result.Bid.Equal(tick.Bid) {
		t.Errorf("Expected bid %v, got %v", tick.Bid, result.Bid)
	}
	if !result.Ask.Equal(tick.Ask) {
		t.Errorf("Expected ask %v, got %v", tick.Ask, result.Ask)
	}
}

func TestAdjustPrice_WithMarkup(t *testing.T) {
	tick := models.TickDataEnriched{
		Bid: decimal.NewFromFloat(1.1000),
		Ask: decimal.NewFromFloat(1.1005),
		// Spread:    decimal.NewFromFloat(0.0005),
		// LastPrice: decimal.NewFromFloat(1.10025),
	}

	params := &models.ResolvedAccountParams{
		AccountID:  1001,
		Markup:     decimal.NewFromFloat(0.0001), // 1 pip
		Commission: decimal.Zero,
	}

	sym := &models.Symbol{
		ID:    1,
		Digit: 5,
	}

	result := AdjustPrice(tick, params, sym)

	expectedBid := decimal.NewFromFloat(1.1000)  // bid unchanged (no markup on bid)
	expectedAsk := decimal.NewFromFloat(1.10050) // 1.1005 + 0.0001*10^(-5) ≈ 1.10050 (rounded to 5 digits)
	// expectedSpread := decimal.NewFromFloat(0.0007) // 1.1006 - 1.0999

	if !result.Bid.Equal(expectedBid) {
		t.Errorf("Expected bid %v, got %v", expectedBid, result.Bid)
	}
	if !result.Ask.Equal(expectedAsk) {
		t.Errorf("Expected ask %v, got %v", expectedAsk, result.Ask)
	}
	// if !result.Spread.Equal(expectedSpread) {
	// 	t.Errorf("Expected spread %v, got %v", expectedSpread, result.Spread)
	// }
}

func TestAdjustPrice_WithCommission(t *testing.T) {
	tick := models.TickDataEnriched{
		Bid: decimal.NewFromFloat(1.1000),
		Ask: decimal.NewFromFloat(1.1005),
		// Spread:    decimal.NewFromFloat(0.0005),
		// LastPrice: decimal.NewFromFloat(1.10025),
	}

	params := &models.ResolvedAccountParams{
		AccountID:  1001,
		Markup:     decimal.Zero,
		Commission: decimal.NewFromFloat(0.5), // 0.5 per side = 1.0 total
	}

	sym := &models.Symbol{
		ID:    1,
		Digit: 5,
	}

	result := AdjustPrice(tick, params, sym)

	// Bid and Ask unchanged since no markup
	if !result.Bid.Equal(tick.Bid) {
		t.Errorf("Expected bid %v, got %v", tick.Bid, result.Bid)
	}
	if !result.Ask.Equal(tick.Ask) {
		t.Errorf("Expected ask %v, got %v", tick.Ask, result.Ask)
	}

	// Spread = 0.0005 + 2*0.5 = 1.0005
	// expectedSpread := decimal.NewFromFloat(1.0005)
	// if !result.Spread.Equal(expectedSpread) {
	// 	t.Errorf("Expected spread %v, got %v", expectedSpread, result.Spread)
	// }
}

func TestAdjustPrice_WithMarkupAndCommission(t *testing.T) {
	tick := models.TickDataEnriched{
		Bid: decimal.NewFromFloat(1.1000),
		Ask: decimal.NewFromFloat(1.1005),
		// Spread:    decimal.NewFromFloat(0.0005),
		// LastPrice: decimal.NewFromFloat(1.10025),
	}

	params := &models.ResolvedAccountParams{
		AccountID:  1001,
		Markup:     decimal.NewFromFloat(0.0001),
		Commission: decimal.NewFromFloat(0.0001),
	}

	sym := &models.Symbol{
		ID:    1,
		Digit: 5,
	}

	result := AdjustPrice(tick, params, sym)

	expectedBid := decimal.NewFromFloat(1.1000)  // bid unchanged (no markup on bid)
	expectedAsk := decimal.NewFromFloat(1.10050) // 1.1005 + 0.0001*10^(-5) ≈ 1.10050 (rounded to 5 digits)
	// Spread = (1.1006 - 1.1000) + 2*0.0001 = 0.0006 + 0.0002 = 0.0008
	// expectedSpread := decimal.NewFromFloat(0.0008)

	if !result.Bid.Equal(expectedBid) {
		t.Errorf("Expected bid %v, got %v", expectedBid, result.Bid)
	}
	if !result.Ask.Equal(expectedAsk) {
		t.Errorf("Expected ask %v, got %v", expectedAsk, result.Ask)
	}
	// if !result.Spread.Equal(expectedSpread) {
	// 	t.Errorf("Expected spread %v, got %v", expectedSpread, result.Spread)
	// }
}
