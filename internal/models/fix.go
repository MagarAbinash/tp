package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type TickDataEnriched struct {
	ID        int             `json:"id"`
	SymbolID  int             `json:"symbol_id"`
	Bid       decimal.Decimal `json:"bid"`
	Ask       decimal.Decimal `json:"ask"`
	High      decimal.Decimal `json:"high"`
	Low       decimal.Decimal `json:"low"`
	Timestamp time.Time       `json:"timestamp"`
	Spread    decimal.Decimal `json:"spread"`
	LastPrice decimal.Decimal `json:"last_price"`
}
