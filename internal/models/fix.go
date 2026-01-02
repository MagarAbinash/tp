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

type MinuteBar struct {
	ID          int             `db:"id" json:"id"`
	SymbolID    int             `db:"symbol_id" json:"symbol_id"`
	Timestamp   time.Time       `db:"timestamp" json:"timestamp"`
	OpenBid     decimal.Decimal `db:"open_bid" json:"open_bid"`
	HighBid     decimal.Decimal `db:"high_bid" json:"high_bid"`
	LowBid      decimal.Decimal `db:"low_bid" json:"low_bid"`
	CloseBid    decimal.Decimal `db:"close_bid" json:"close_bid"`
	OpenAsk     decimal.Decimal `db:"open_ask" json:"open_ask"`
	HighAsk     decimal.Decimal `db:"high_ask" json:"high_ask"`
	LowAsk      decimal.Decimal `db:"low_ask" json:"low_ask"`
	CloseAsk    decimal.Decimal `db:"close_ask" json:"close_ask"`
	TickCount   int             `db:"tick_count" json:"tick_count"`
	Volume      decimal.Decimal `db:"volume" json:"volume"`
	Spread      decimal.Decimal `db:"spread" json:"spread"`
	LastUpdated time.Time       `db:"last_updated" json:"last_updated"`
	CreatedAt   time.Time       `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time       `db:"updated_at" json:"updated_at"`
}
