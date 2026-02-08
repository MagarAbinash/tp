package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type Bar struct {
	Open   decimal.Decimal `json:"o"`
	High   decimal.Decimal `json:"h"`
	Low    decimal.Decimal `json:"l"`
	Close  decimal.Decimal `json:"c"`
	Volume int64           `json:"v"`
}

type TickDataEnriched struct {
	ID        int             `json:"id"`
	Symbol    string          `json:"symbol"`
	TimeFrame string          `json:"tf"`
	Bid       decimal.Decimal `json:"b"`
	Ask       decimal.Decimal `json:"a"`
	Bar       Bar             `json:"bar"`
	Timestamp time.Time       `json:"t"`
}

// CurrentPrice represents the current bid/ask price for a symbol.
type CurrentPrice struct {
	SymbolID  int             `json:"symbolID"`
	Symbol    string          `json:"symbol"`
	Bid       decimal.Decimal `json:"bid"`
	Ask       decimal.Decimal `json:"ask"`
	Timestamp time.Time       `json:"timestamp"`
}
