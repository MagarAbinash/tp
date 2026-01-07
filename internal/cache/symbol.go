package cache

import (
	"centroid-pricing/internal/models"
	"context"
	"fmt"
	"strconv"
)

const (
	symbolByNameKeyPrefix = "symbol:name:" // symbol:name:XAUUSD → full Symbol JSON
	symbolByIDKeyPrefix   = "symbol:id:"   // symbol:id:1 → full Symbol JSON
	symbolsAllKey         = "symbols:all"  // symbols:all → []Symbol JSON array
)

// SetSymbol stores a Symbol object in Redis, keyed by both name and ID (never expires)
func (s *service) SetSymbol(ctx context.Context, symbol models.Symbol) error {
	nameKey := symbolByNameKeyPrefix + symbol.Symbol
	idKey := symbolByIDKeyPrefix + strconv.Itoa(symbol.ID)

	// Store by name (0 = never expires)
	if err := s.Set(ctx, nameKey, symbol, 0); err != nil {
		return fmt.Errorf("failed to cache symbol by name %s: %w", symbol.Symbol, err)
	}

	// Store by ID
	if err := s.Set(ctx, idKey, symbol, 0); err != nil {
		return fmt.Errorf("failed to cache symbol by ID %d: %w", symbol.ID, err)
	}

	return nil
}

// GetSymbolByName returns the full Symbol object for a given symbol name
func (s *service) GetSymbolByName(ctx context.Context, name string) *models.Symbol {
	key := symbolByNameKeyPrefix + name
	var symbol models.Symbol
	if err := s.GetJSON(ctx, key, &symbol); err != nil {
		return nil
	}
	return &symbol
}

// GetSymbolByID returns the full Symbol object for a given symbol ID
func (s *service) GetSymbolByID(ctx context.Context, id int) *models.Symbol {
	key := symbolByIDKeyPrefix + strconv.Itoa(id)
	var symbol models.Symbol
	if err := s.GetJSON(ctx, key, &symbol); err != nil {
		return nil
	}
	return &symbol
}

// DeleteSymbol removes a symbol from the cache by both name and ID
func (s *service) DeleteSymbol(ctx context.Context, name string, id int) error {
	nameKey := symbolByNameKeyPrefix + name
	idKey := symbolByIDKeyPrefix + strconv.Itoa(id)

	if err := s.Delete(ctx, nameKey, idKey); err != nil {
		return fmt.Errorf("failed to delete symbol from cache: %w", err)
	}
	return nil
}

// SetAllSymbols caches the entire symbols array + individual symbols (never expires)
func (s *service) SetAllSymbols(ctx context.Context, symbols []models.Symbol) error {
	if err := s.Set(ctx, symbolsAllKey, symbols, 0); err != nil {
		return fmt.Errorf("failed to cache all symbols: %w", err)
	}
	// Also cache individual symbols for name/ID lookups
	for _, symbol := range symbols {
		_ = s.SetSymbol(ctx, symbol)
	}
	return nil
}

// GetAllSymbols retrieves the cached symbols array
func (s *service) GetAllSymbols(ctx context.Context) []models.Symbol {
	var symbols []models.Symbol
	if err := s.GetJSON(ctx, symbolsAllKey, &symbols); err != nil {
		return nil
	}
	return symbols
}
