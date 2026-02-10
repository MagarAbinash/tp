package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// {
//             "contract_size": 100000,
//             "created_at": "2025-11-06 13:19:35",
//             "digits": 5,
//             "id": 180,
//             "lot_step": "0.01",
//             "max_lot": "30.00",
//             "min_lot": "0.01",
//             "quote_currency": "CAD",
//             "spread": "", // remaining
//             "symbol": "AUDCAD",
//             "symbol_description": "Australian Dollar vs Canadian Dollar",
//             "symbol_id": 1,
//             "tick_size": "0", // remaining
//             "tick_value": "0.1", // remaining
//             "trading_hours": "00:00 -23:58",
//             "updated_at": "2025-12-18 11:33:40"
//         }

type Symbol struct {
	ID              int             `json:"id"`
	SymbolID        int             `json:"symbol_id"`
	Symbol          string          `json:"symbol"`
	CategoryID      *int            `json:"category_id"`
	Description     *string         `json:"symbol_description"`
	ContractSize    int             `json:"contract_size"`
	Digit           int             `json:"digits"`
	QuoteCCY        *string         `json:"quote_currency"`
	MinLot          decimal.Decimal `json:"min_lot"`
	MaxLot          decimal.Decimal `json:"max_lot"`
	LotStep         decimal.Decimal `json:"lot_step"`
	TradingHours    *string         `json:"trading_hours"`
	PreviousClosing decimal.Decimal `json:"previous_closing"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	ArchivedAt      *time.Time      `json:"archived_at"`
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

type SymbolAdmin struct {
	ID           int             `json:"id"`
	Symbol       string          `json:"symbol"`
	CategoryID   *int            `json:"category_id"`
	Description  *string         `json:"symbol_description"`
	ContractSize int             `json:"contract_size"`
	Digit        int             `json:"digits"`
	QuoteCCY     *string         `json:"quote_currency"`
	MinLot       decimal.Decimal `json:"min_lot"`
	MaxLot       decimal.Decimal `json:"max_lot"`
	LotStep      decimal.Decimal `json:"lot_step"`
	TradingHours *string         `json:"trading_hours"`
	Leverage     int             `json:"leverage"`
	Commission   decimal.Decimal `json:"commission"`
	Markup       decimal.Decimal `json:"markup"`
	Slippage     decimal.Decimal `json:"slippage"`
	LongSwap     decimal.Decimal `json:"long_swap"`
	ShortSwap    decimal.Decimal `json:"short_swap"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}
