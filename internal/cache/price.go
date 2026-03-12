package cache

import (
	"centroid-pricing/internal/models"
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

const (
	// PriceKeyPrefix is the prefix for price cache keys
	PriceKeyPrefix = "price"
	// PriceTTL is the time-to-live for price cache entries
	// Set to 1 minute to ensure stale prices are eventually cleaned up
	PriceTTL = 1 * time.Minute
)

// priceKeyByID generates the cache key for a price by symbol ID.
// Format: price:id:<symbol_id>
func priceKeyByID(symbolID int) string {
	return fmt.Sprintf("%s:id:%d", PriceKeyPrefix, symbolID)
}

// priceKeyByName generates the cache key for a price by symbol name.
// Format: price:name:<symbol_name>
func priceKeyByName(symbol string) string {
	return fmt.Sprintf("%s:name:%s", PriceKeyPrefix, symbol)
}

// SetCurrentPrice stores the current price for a symbol in the cache.
// It stores by both symbol ID and symbol name for flexible lookups.
func (s *service) SetCurrentPrice(ctx context.Context, price *models.CurrentPrice) error {
	if price == nil {
		return fmt.Errorf("price cannot be nil")
	}

	// Store by symbol ID
	keyByID := priceKeyByID(price.SymbolID)
	if err := s.Set(ctx, keyByID, price, PriceTTL); err != nil {
		return fmt.Errorf("failed to set price by ID: %w", err)
	}

	// Store by symbol name
	keyByName := priceKeyByName(price.Symbol)
	if err := s.Set(ctx, keyByName, price, PriceTTL); err != nil {
		return fmt.Errorf("failed to set price by name: %w", err)
	}

	return nil
}

// SetCurrentPriceFromTick updates the cached price from a tick data event.
// This is the primary method called by the tick subscriber.
func (s *service) SetCurrentPriceFromTick(ctx context.Context, tick *models.TickDataEnriched) error {
	if tick == nil {
		return fmt.Errorf("tick data cannot be nil")
	}

	price := &models.CurrentPrice{
		SymbolID:  tick.ID,
		Symbol:    tick.Symbol,
		Bid:       tick.Bid,
		Ask:       tick.Ask,
		Timestamp: tick.Timestamp,
	}

	return s.SetCurrentPrice(ctx, price)
}

// GetCurrentPriceByID retrieves the current price for a symbol by its ID.
// Returns nil if not found.
func (s *service) GetCurrentPriceByID(ctx context.Context, symbolID int) *models.CurrentPrice {
	key := priceKeyByID(symbolID)
	var price models.CurrentPrice
	if err := s.GetJSON(ctx, key, &price); err != nil {
		return nil
	}
	return &price
}

// GetCurrentPriceByName retrieves the current price for a symbol by its name.
// Returns nil if not found.
func (s *service) GetCurrentPriceByName(ctx context.Context, symbol string) *models.CurrentPrice {
	key := priceKeyByName(symbol)
	var price models.CurrentPrice
	if err := s.GetJSON(ctx, key, &price); err != nil {
		return nil
	}
	return &price
}

// GetBidByID retrieves only the bid price for a symbol by ID.
// Returns zero if not found.
func (s *service) GetBidByID(ctx context.Context, symbolID int) decimal.Decimal {
	price := s.GetCurrentPriceByID(ctx, symbolID)
	if price == nil {
		return decimal.Zero
	}
	return price.Bid
}

// GetAskByID retrieves only the ask price for a symbol by ID.
// Returns zero if not found.
func (s *service) GetAskByID(ctx context.Context, symbolID int) decimal.Decimal {
	price := s.GetCurrentPriceByID(ctx, symbolID)
	if price == nil {
		return decimal.Zero
	}
	return price.Ask
}

// GetBidByName retrieves only the bid price for a symbol by name.
// Returns zero if not found.
func (s *service) GetBidByName(ctx context.Context, symbol string) decimal.Decimal {
	price := s.GetCurrentPriceByName(ctx, symbol)
	if price == nil {
		return decimal.Zero
	}
	return price.Bid
}

// GetAskByName retrieves only the ask price for a symbol by name.
// Returns zero if not found.
func (s *service) GetAskByName(ctx context.Context, symbol string) decimal.Decimal {
	price := s.GetCurrentPriceByName(ctx, symbol)
	if price == nil {
		return decimal.Zero
	}
	return price.Ask
}

// DeletePrice removes a price from the cache by both ID and name.
func (s *service) DeletePrice(ctx context.Context, symbolID int, symbol string) error {
	keyByID := priceKeyByID(symbolID)
	keyByName := priceKeyByName(symbol)
	return s.Delete(ctx, keyByID, keyByName)
}
