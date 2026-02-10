package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type AccountGroupSymbolCategoryParam struct {
	ID               int             `json:"id" db:"id"`
	AccountGroupID   int             `json:"accountGroupID" db:"account_group_id"`
	SymbolCategoryID int             `json:"symbolCategoryID" db:"symbol_category_id"`
	Leverage         int             `json:"leverage" db:"leverage"`
	Commission       decimal.Decimal `json:"commission" db:"commission"`
	Markup           decimal.Decimal `json:"markup" db:"markup"`
	Slippage         decimal.Decimal `json:"slippage" db:"slippage"`
	LongSwap         decimal.Decimal `json:"longSwap" db:"long_swap"`
	ShortSwap        decimal.Decimal `json:"shortSwap" db:"short_swap"`
	CreatedAt        time.Time       `json:"createdAt" db:"created_at"`
}

type AccountGroupSymbolParam struct {
	ID            int             `json:"id" db:"id"`
	SymbolGroupID int             `json:"symbolGroupID" db:"symbol_group_id"`
	Leverage      int             `json:"leverage" db:"leverage"`
	Commission    decimal.Decimal `json:"commission" db:"commission"`
	Markup        decimal.Decimal `json:"markup" db:"markup"`
	Slippage      decimal.Decimal `json:"slippage" db:"slippage"`
	LongSwap      decimal.Decimal `json:"longSwap" db:"long_swap"`
	ShortSwap     decimal.Decimal `json:"shortSwap" db:"short_swap"`
	CreatedAt     time.Time       `json:"createdAt" db:"created_at"`
}

type Account struct {
	ID              int             `json:"id" db:"id"`
	ClientID        int             `json:"clientID" db:"client_id"`
	GroupID         int             `json:"groupID" db:"group_id"`
	BookID          int             `json:"bookID" db:"book_id"`
	Leverage        int             `json:"leverage" db:"leverage"`
	TradeStatus     bool            `json:"tradeStatus" db:"trade_status"`
	DrawDownEnabled bool            `json:"drawDownEnabled" db:"draw_down_enabled"`
	DailyDrawDown   decimal.Decimal `json:"dailyDrawDown" db:"daily_draw_down"`
	MaxDrawDown     decimal.Decimal `json:"maxDrawDown" db:"max_draw_down"`
	CreatedAt       time.Time       `json:"createdAt" db:"created_at"`
	UpdatedAt       time.Time       `json:"updatedAt" db:"updated_at"`
}

type AccountParameter struct {
	ID         int             `json:"id" db:"id"`
	AccountID  int             `json:"accountID" db:"account_id"`
	Commission decimal.Decimal `json:"commission" db:"commission"`
	Markup     decimal.Decimal `json:"markup" db:"markup"`
	Slippage   decimal.Decimal `json:"slippage" db:"slippage"`
	LongSwap   decimal.Decimal `json:"longSwap" db:"long_swap"`
	ShortSwap  decimal.Decimal `json:"shortSwap" db:"short_swap"`
	CreatedAt  time.Time       `json:"createdAt" db:"created_at"`
	UpdatedAt  time.Time       `json:"updatedAt" db:"updated_at"`
}

type AccountSymbolParameter struct {
	ID         int             `json:"id" db:"id"`
	AccountID  int             `json:"accountID" db:"account_id"`
	SymbolID   int             `json:"symbolID" db:"symbol_id"`
	Commission decimal.Decimal `json:"commission" db:"commission"`
	Markup     decimal.Decimal `json:"markup" db:"markup"`
	Slippage   decimal.Decimal `json:"slippage" db:"slippage"`
	LongSwap   decimal.Decimal `json:"longSwap" db:"long_swap"`
	ShortSwap  decimal.Decimal `json:"shortSwap" db:"short_swap"`
	CreatedAt  time.Time       `json:"createdAt" db:"created_at"`
	UpdatedAt  time.Time       `json:"updatedAt" db:"updated_at"`
}

type ResolvedAccountParams struct {
	AccountID  int             `json:"account_id"`
	SymbolID   int             `json:"symbol_id"`
	Leverage   int             `json:"leverage"`
	Commission decimal.Decimal `json:"commission"`
	Markup     decimal.Decimal `json:"markup"`
	Slippage   decimal.Decimal `json:"slippage"`
	LongSwap   decimal.Decimal `json:"long_swap"`
	ShortSwap  decimal.Decimal `json:"short_swap"`
	Source     string          `json:"source"` // tracks which level provided params
}

type SymbolGroup struct {
	ID               int             `json:"id" db:"id"`
	AccountGroupID   int             `json:"accountGroupID" db:"account_group_id"`
	SymbolCategoryID int             `json:"symbolCategoryID" db:"symbol_category_id"`
	SymbolID         int             `json:"symbolID" db:"symbol_id"`
	Leverage         int             `json:"leverage" db:"leverage"`
	Commission       decimal.Decimal `json:"commission" db:"commission"`
	Markup           decimal.Decimal `json:"markup" db:"markup"`
	Slippage         decimal.Decimal `json:"slippage" db:"slippage"`
	LongSwap         decimal.Decimal `json:"longSwap" db:"long_swap"`
	ShortSwap        decimal.Decimal `json:"shortSwap" db:"short_swap"`
}

// type GroupSymbolCategory struct {
// 	ID               int             `json:"id" db:"id"`
// 	AccountGroupID   int             `json:"accountGroupID" db:"account_group_id"`
// 	SymbolCategoryID int             `json:"symbolCategoryID" db:"symbol_category_id"`
// 	Leverage         int             `json:"leverage" db:"leverage"`
// 	Commission       decimal.Decimal `json:"commission" db:"commission"`
// 	Markup           decimal.Decimal `json:"markup" db:"markup"`
// 	Slippage         decimal.Decimal `json:"slippage" db:"slippage"`
// 	LongSwap         decimal.Decimal `json:"longSwap" db:"long_swap"`
// 	ShortSwap        decimal.Decimal `json:"shortSwap" db:"short_swap"`
// 	Symbols          []SymbolGroup   `json:"symbols" db:"symbols"`
// }
