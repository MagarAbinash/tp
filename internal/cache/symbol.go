package cache

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

const (
	symbolNameKeyPrefix = "symbol:name:" // symbol:name:XAUUSD → "1"
	symbolIDKeyPrefix   = "symbol:id:"   // symbol:id:1 → "XAUUSD"
	symbolCacheExpiry   = 24 * time.Hour
)

// SetSymbol stores a symbol name→ID and ID→name mapping in Redis
func (s *service) SetSymbol(ctx context.Context, name string, id int) error {
	nameKey := symbolNameKeyPrefix + name
	idKey := symbolIDKeyPrefix + strconv.Itoa(id)

	// Store name → ID mapping
	if err := s.Set(ctx, nameKey, id, symbolCacheExpiry); err != nil {
		return fmt.Errorf("failed to cache symbol name %s: %w", name, err)
	}

	// Store ID → name mapping
	if err := s.Set(ctx, idKey, name, symbolCacheExpiry); err != nil {
		return fmt.Errorf("failed to cache symbol ID %d: %w", id, err)
	}

	return nil
}

// GetSymbolID returns the symbol ID for a given symbol name
// Returns 0 if symbol is not found
func (s *service) GetSymbolID(ctx context.Context, name string) int {
	key := symbolNameKeyPrefix + name
	result, err := s.Get(ctx, key)
	if err != nil {
		return 0
	}

	id, err := strconv.Atoi(result)
	if err != nil {
		return 0
	}
	return id
}

// GetSymbolName returns the symbol name for a given symbol ID
// Returns empty string if symbol is not found
func (s *service) GetSymbolName(ctx context.Context, id int) string {
	key := symbolIDKeyPrefix + strconv.Itoa(id)
	result, err := s.Get(ctx, key)
	if err != nil {
		return ""
	}
	return result
}

// DeleteSymbol removes a symbol from the cache
func (s *service) DeleteSymbol(ctx context.Context, name string, id int) error {
	nameKey := symbolNameKeyPrefix + name
	idKey := symbolIDKeyPrefix + strconv.Itoa(id)

	if err := s.Delete(ctx, nameKey, idKey); err != nil {
		return fmt.Errorf("failed to delete symbol from cache: %w", err)
	}
	return nil
}
