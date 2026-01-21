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

type RequestBar struct {
	Limit     int       `json:"limit"`
	SymbolID  int       `json:"symbol_id"`
	TimeFrame string    `json:"tf"`
	EndTime   time.Time `json:"end_time"`
}

type ResponseBar struct {
	Close     decimal.Decimal `json:"c"`
	High      decimal.Decimal `json:"h"`
	Low       decimal.Decimal `json:"l"`
	Open      decimal.Decimal `json:"o"`
	Timestamp time.Time       `json:"t"`
	Volume    decimal.Decimal `json:"v"`
}

type MinuteBarResponse struct {
	Bars        []ResponseBar `json:"bars"`
	SymbolID    int           `json:"id"`
	EndTimeUsed time.Time     `json:"end_time_used"`
	Limit       int           `json:"limit"`
	StartTime   time.Time     `json:"t"`
	TimeFrame   string        `json:"tf"`
}
