package models

import (
	"errors"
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
	ID           int             `json:"id"`
	SymbolID     int             `json:"symbol_id"`
	Symbol       string          `json:"symbol"`
	CategoryID   *int            `json:"category_id"`
	Category     string          `json:"category"`
	Description  *string         `json:"symbol_description"`
	ContractSize int             `json:"contract_size"`
	Digit        int             `json:"digits"`
	PipSize      decimal.Decimal `json:"pip_size"`
	QuoteCCY     *string         `json:"quote_currency"`
	MinLot       decimal.Decimal `json:"min_lot"`
	MaxLot       decimal.Decimal `json:"max_lot"`
	LotStep      decimal.Decimal `json:"lot_step"`
	TradingHours *string         `json:"trading_hours"`
	LTPBid       decimal.Decimal `json:"previous_closing"`
	LTPAsk       decimal.Decimal `json:"previous_closing_ask"`
	Commission   decimal.Decimal `json:"commission"`
	Markup       string          `json:"spread"`
	LongSwap     decimal.Decimal `json:"long_swap"`
	ShortSwap    decimal.Decimal `json:"short_swap"`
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

type SymbolAdmin struct {
	ID            int             `json:"id"`
	Symbol        string          `json:"symbol"`
	DisplaySymbol *string         `json:"display_symbol"`
	CategoryID    *int            `json:"category_id"`
	Description   *string         `json:"symbol_description"`
	ContractSize  int             `json:"contract_size"`
	Digit         int             `json:"digits"`
	QuoteCCY      *string         `json:"quote_currency"`
	MinLot        decimal.Decimal `json:"min_lot"`
	MaxLot        decimal.Decimal `json:"max_lot"`
	LotStep       decimal.Decimal `json:"lot_step"`
	TradingHours  *string         `json:"trading_hours"`
	Leverage      int             `json:"leverage"`
	Commission    decimal.Decimal `json:"commission"`
	Markup        decimal.Decimal `json:"markup"`
	Slippage      decimal.Decimal `json:"slippage"`
	LongSwap      decimal.Decimal `json:"long_swap"`
	ShortSwap     decimal.Decimal `json:"short_swap"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

func (s SymbolAdmin) Validate(method string) error {
	if method == "PUT" {
		if s.ID <= 0 {
			return errors.New("invalid symbol id")
		}
	}
	if s.Symbol == "" {
		return errors.New("symbol name is required")
	}
	if s.CategoryID == nil {
		return errors.New("category id is required")
	}
	if s.ContractSize <= 0 {
		return errors.New("contract size is required")
	}
	if s.Digit <= 0 || s.Digit > 10 {
		return errors.New("digit must be between 1 and 10")
	}
	if s.MinLot.LessThan(decimal.Zero) {
		return errors.New("min lot is required")
	}
	if s.MaxLot.LessThan(decimal.Zero) {
		return errors.New("max lot is required")
	}
	if s.LotStep.LessThan(decimal.Zero) {
		return errors.New("lot step is required")
	}
	if s.TradingHours == nil {
		return errors.New("trading hours is required")
	}
	if s.Leverage <= 0 {
		return errors.New("leverage is required")
	}
	if s.Commission.LessThan(decimal.Zero) {
		return errors.New("commission is required")
	}
	if s.Markup.LessThan(decimal.Zero) {
		return errors.New("markup is required")
	}
	if s.Slippage.LessThan(decimal.Zero) {
		return errors.New("slippage is required")
	}
	if s.LongSwap.LessThan(decimal.Zero) {
		return errors.New("long swap is required")
	}
	if s.ShortSwap.LessThan(decimal.Zero) {
		return errors.New("short swap is required")
	}
	return nil
}

type SymbolSeed struct {
	Symbol       string          `db:"symbol"`
	CategoryID   *int            `db:"category_id"`
	Description  *string         `db:"description"`
	ContractSize int             `db:"contract_size"`
	Digit        int             `db:"digit"`
	QuoteCcy     *string         `db:"quote_ccy"`
	MinLot       decimal.Decimal `db:"min_lot"`
	MaxLot       decimal.Decimal `db:"max_lot"`
	LotStep      decimal.Decimal `db:"lot_step"`
	TradingHours *string         `db:"trading_hours"`
}

func (s SymbolSeed) Validate() error {
	if s.Symbol == "" {
		return errors.New("symbol name is required")
	}
	if s.CategoryID == nil {
		return errors.New("category id is required")
	}
	if s.ContractSize <= 0 {
		return errors.New("contract size is required")
	}
	if s.Digit <= 0 || s.Digit > 10 {
		return errors.New("digit must be between 1 and 10")
	}
	if s.MinLot.LessThan(decimal.Zero) {
		return errors.New("min lot is required")
	}
	if s.MaxLot.LessThan(decimal.Zero) {
		return errors.New("max lot is required")
	}
	if s.LotStep.LessThan(decimal.Zero) {
		return errors.New("lot step is required")
	}
	if s.TradingHours == nil {
		return errors.New("trading hours is required")
	}
	return nil
}
