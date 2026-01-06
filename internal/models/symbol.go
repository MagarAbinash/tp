package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type Symbol struct {
	ID           int             `json:"id"`
	Symbol       string          `json:"symbol"`
	CategoryID   int             `json:"category_id"`
	Description  *string         `json:"description"`
	ContractSize int             `json:"contract_size"`
	Digit        int             `json:"digit"`
	QuoteCCY     *string         `json:"quote_ccy"`
	MinLot       decimal.Decimal `json:"min_lot"`
	MaxLot       decimal.Decimal `json:"max_lot"`
	LotStep      decimal.Decimal `json:"lot_step"`
	TradingHours *string         `json:"trading_hours"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	ArchivedAt   *time.Time      `json:"archived_at"`
}

type SymbolParameter struct {
	SymbolID   int             `json:"symbol_id"`
	Leverage   int             `json:"leverage"`
	Commission decimal.Decimal `json:"commission"`
	Markup     decimal.Decimal `json:"markup"`
	Slippage   decimal.Decimal `json:"slippage"`
	LongSwap   decimal.Decimal `json:"long_swap"`
	ShortSwap  decimal.Decimal `json:"short_swap"`
	CreatedAt  time.Time       `json:"created_at"`
}

type SymbolCategory struct {
	ID          int             `json:"id"`
	Category    string          `json:"category"`
	Description *string         `json:"description"`
	Leverage    int             `json:"leverage"`
	Commission  decimal.Decimal `json:"commission"`
	Markup      decimal.Decimal `json:"markup"`
	Slippage    decimal.Decimal `json:"slippage"`
	LongSwap    decimal.Decimal `json:"long_swap"`
	ShortSwap   decimal.Decimal `json:"short_swap"`
	CreatedAt   time.Time       `json:"created_at"`
	ArchivedAt  *time.Time      `json:"archived_at"`
}
