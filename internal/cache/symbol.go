package cache

import (
	"centroid-pricing/internal/models"
	"context"
	"fmt"
	"strconv"
)

const (
	symbolByNameKeyPrefix      = "symbol:name:"          // symbol:name:XAUUSD → full Symbol JSON
	symbolByIDKeyPrefix        = "symbol:id:"            // symbol:id:1 → full Symbol JSON
	symbolsByCategoryKeyPrefix = "symbols:category:"     // symbols:category:1 → []Symbol JSON array for category
	symbolsAllKey              = "symbols:all"           // symbols:all → []Symbol JSON array
	categoryByIDKeyPrefix      = "symbol_category:id:"   // symbol_category:id:1 → full SymbolCategory JSON
	categoriesAllKey           = "symbol_categories:all" // symbol_categories:all → []SymbolCategory JSON array
)

// ============================================
// Symbol Caching
// ============================================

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

// SetAllSymbols caches the entire symbols array + individual symbols + symbols by category (never expires)
func (s *service) SetAllSymbols(ctx context.Context, symbols []models.Symbol) error {
	if err := s.Set(ctx, symbolsAllKey, symbols, 0); err != nil {
		return fmt.Errorf("failed to cache all symbols: %w", err)
	}

	// Group symbols by category
	categoryMap := make(map[int][]models.Symbol)
	for _, symbol := range symbols {
		_ = s.SetSymbol(ctx, symbol)
		if symbol.CategoryID != nil {
			categoryMap[*symbol.CategoryID] = append(categoryMap[*symbol.CategoryID], symbol)
		}
	}

	// Cache symbols by category
	for categoryID, categorySymbols := range categoryMap {
		_ = s.SetSymbolsByCategory(ctx, categoryID, categorySymbols)
	}

	return nil
}

// SetSymbolsByCategory stores symbols for a specific category (never expires)
func (s *service) SetSymbolsByCategory(ctx context.Context, categoryID int, symbols []models.Symbol) error {
	key := symbolsByCategoryKeyPrefix + strconv.Itoa(categoryID)
	if err := s.Set(ctx, key, symbols, 0); err != nil {
		return fmt.Errorf("failed to cache symbols for category %d: %w", categoryID, err)
	}
	return nil
}

// GetSymbolsByCategoryID retrieves all symbols for a given category ID
func (s *service) GetSymbolsByCategoryID(ctx context.Context, categoryID int) []models.Symbol {
	key := symbolsByCategoryKeyPrefix + strconv.Itoa(categoryID)
	var symbols []models.Symbol
	if err := s.GetJSON(ctx, key, &symbols); err != nil {
		return nil
	}
	return symbols
}

// GetAllSymbols retrieves the cached symbols array
func (s *service) GetAllSymbols(ctx context.Context) []models.Symbol {
	var symbols []models.Symbol
	if err := s.GetJSON(ctx, symbolsAllKey, &symbols); err != nil {
		return nil
	}
	return symbols
}

// RefreshSymbols clears all symbol-related keys from cache and restores them with the provided symbols.
func (s *service) RefreshSymbols(ctx context.Context, symbols []models.Symbol) error {
	// Define all symbol-related key patterns to clear
	patterns := []string{
		symbolByNameKeyPrefix + "*",
		symbolByIDKeyPrefix + "*",
		symbolsByCategoryKeyPrefix + "*",
	}

	// Scan and delete keys matching each pattern
	for _, pattern := range patterns {
		iter := s.client.Scan(ctx, 0, pattern, 0).Iterator()
		for iter.Next(ctx) {
			if err := s.client.Del(ctx, iter.Val()).Err(); err != nil {
				return fmt.Errorf("failed to delete key %s: %w", iter.Val(), err)
			}
		}
		if err := iter.Err(); err != nil {
			return fmt.Errorf("failed to scan keys with pattern %s: %w", pattern, err)
		}
	}

	// Delete the "all symbols" key
	if err := s.Delete(ctx, symbolsAllKey); err != nil {
		return fmt.Errorf("failed to delete all symbols key: %w", err)
	}

	// Restore symbols in cache
	if err := s.SetAllSymbols(ctx, symbols); err != nil {
		return fmt.Errorf("failed to restore symbols in cache: %w", err)
	}

	return nil
}

// ============================================
// Symbol Category Caching
// ============================================

// SetSymbolCategory stores a SymbolCategory object in Redis (never expires)
func (s *service) SetSymbolCategory(ctx context.Context, category models.SymbolCategory) error {
	key := categoryByIDKeyPrefix + strconv.Itoa(category.ID)
	if err := s.Set(ctx, key, category, 0); err != nil {
		return fmt.Errorf("failed to cache symbol category %d: %w", category.ID, err)
	}
	return nil
}

// GetSymbolCategoryByID returns the full SymbolCategory object for a given ID
func (s *service) GetSymbolCategoryByID(ctx context.Context, id int) *models.SymbolCategory {
	key := categoryByIDKeyPrefix + strconv.Itoa(id)
	var category models.SymbolCategory
	if err := s.GetJSON(ctx, key, &category); err != nil {
		return nil
	}
	return &category
}

// SetAllSymbolCategories caches the entire categories array + individual categories
func (s *service) SetAllSymbolCategories(ctx context.Context, categories []models.SymbolCategory) error {
	if err := s.Set(ctx, categoriesAllKey, categories, 0); err != nil {
		return fmt.Errorf("failed to cache all symbol categories: %w", err)
	}
	// Also cache individual categories for ID lookups
	for _, category := range categories {
		_ = s.SetSymbolCategory(ctx, category)
	}
	return nil
}

// GetAllSymbolCategories retrieves the cached categories array
func (s *service) GetAllSymbolCategories(ctx context.Context) []models.SymbolCategory {
	var categories []models.SymbolCategory
	if err := s.GetJSON(ctx, categoriesAllKey, &categories); err != nil {
		return nil
	}
	return categories
}

// RefreshSymbolCategories clears all symbol category-related keys from cache and restores them with the provided categories.
func (s *service) RefreshSymbolCategories(ctx context.Context, categories []models.SymbolCategory) error {
	// Scan and delete keys matching the category ID pattern
	pattern := categoryByIDKeyPrefix + "*"
	iter := s.client.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {
		if err := s.client.Del(ctx, iter.Val()).Err(); err != nil {
			return fmt.Errorf("failed to delete key %s: %w", iter.Val(), err)
		}
	}
	if err := iter.Err(); err != nil {
		return fmt.Errorf("failed to scan keys with pattern %s: %w", pattern, err)
	}

	// Delete the "all categories" key
	if err := s.Delete(ctx, categoriesAllKey); err != nil {
		return fmt.Errorf("failed to delete all categories key: %w", err)
	}

	// Restore categories in cache
	if err := s.SetAllSymbolCategories(ctx, categories); err != nil {
		return fmt.Errorf("failed to restore symbol categories in cache: %w", err)
	}

	return nil
}

func (s *service) UpdateSymbolCategory(ctx context.Context, category models.SymbolCategory) error {
	// Update individual category cache
	if err := s.SetSymbolCategory(ctx, category); err != nil {
		return err
	}

	// Invalidate the all-categories cache to force fresh fetch on next request
	if err := s.Delete(ctx, categoriesAllKey); err != nil {
		return fmt.Errorf("failed to invalidate all categories cache: %w", err)
	}

	return nil
}

func (s *service) RemoveSymbolCategory(ctx context.Context, id int) error {
	key := categoryByIDKeyPrefix + strconv.Itoa(id)
	if err := s.Delete(ctx, key); err != nil {
		return fmt.Errorf("failed to delete symbol category %d from cache: %w", id, err)
	}
	return nil
}
