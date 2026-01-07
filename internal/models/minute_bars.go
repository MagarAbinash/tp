package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type MinuteBar struct {
	SymbolID    int             `json:"symbol_id"`
	Timestamp   time.Time       `json:"timestamp"`
	OpenBid     decimal.Decimal `json:"open_bid"`
	HighBid     decimal.Decimal `json:"high_bid"`
	LowBid      decimal.Decimal `json:"low_bid"`
	CloseBid    decimal.Decimal `json:"close_bid"`
	OpenAsk     decimal.Decimal `json:"open_ask"`
	HighAsk     decimal.Decimal `json:"high_ask"`
	LowAsk      decimal.Decimal `json:"low_ask"`
	CloseAsk    decimal.Decimal `json:"close_ask"`
	TickCount   int             `json:"tick_count"`
	Volume      decimal.Decimal `json:"volume"`
	CreatedAt   time.Time       `json:"created_at"`
	LastUpdated time.Time       `json:"last_updated"`
}

type MinuteBarResponse struct {
	SymbolID  int             `db:"symbol_id" json:"symbol_id"`
	Timestamp time.Time       `db:"timestamp" json:"timestamp"`
	Open      decimal.Decimal `db:"open_bid" json:"open"`
	High      decimal.Decimal `db:"high_bid" json:"high"`
	Low       decimal.Decimal `db:"low_bid" json:"low"`
	Close     decimal.Decimal `db:"close_bid" json:"close"`
	Volume    decimal.Decimal `db:"volume" json:"volume"`
}
