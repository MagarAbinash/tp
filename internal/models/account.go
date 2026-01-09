package models

import "github.com/shopspring/decimal"

// AccountParams holds trading parameters for a specific account.
// These parameters are used to adjust market data prices per-account.
type AccountParams struct {
	AccountID  int             `json:"account_id"`
	Commission decimal.Decimal `json:"commission"` // Added to spread
	Markup     decimal.Decimal `json:"markup"`     // Price offset in pips
	LongSwap   decimal.Decimal `json:"long_swap"`  // Swap rate for long positions
	ShortSwap  decimal.Decimal `json:"short_swap"` // Swap rate for short positions
}
