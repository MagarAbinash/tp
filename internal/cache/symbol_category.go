package cache

import (
	"centroid-pricing/internal/models"
	"context"
	"fmt"
	"strconv"
)

const (
	symbolCategoryByNameKeyPrefix = "symbol:name:" // symbol:name:XAUUSD → full Symbol JSON
	symbolCategoryByIDKeyPrefix   = "symbol:id:"   // symbol:id:1 → full Symbol JSON
	symbolCategoriesAllKey        = "symbols:all"  // symbols:all → []Symbol JSON array
)

// SetSymbolCategory stores a SymbolCategory object in Redis, keyed by both name and ID (never expires)
func (s *service) SetSymbolCategory(ctx context.Context, symbolCategory models.SymbolCategory) error {
	nameKey := symbolCategoryByNameKeyPrefix + symbolCategory.Category
	idKey := symbolCategoryByIDKeyPrefix + strconv.Itoa(symbolCategory.ID)

	// Store by name (0 = never expires)
	if err := s.Set(ctx, nameKey, symbolCategory, 0); err != nil {
		return fmt.Errorf("failed to cache symbol by name %s: %w", symbolCategory.Category, err)
	}

	// Store by ID
	if err := s.Set(ctx, idKey, symbolCategory, 0); err != nil {
		return fmt.Errorf("failed to cache symbol by ID %d: %w", symbolCategory.ID, err)
	}

	return nil
}

// GetSymbolCategoryByName returns the full SymbolCategory object for a given symbol category name
func (s *service) GetSymbolCategoryByName(ctx context.Context, name string) *models.SymbolCategory {
	key := symbolCategoryByNameKeyPrefix + name
	var symbolCategory models.SymbolCategory
	if err := s.GetJSON(ctx, key, &symbolCategory); err != nil {
		return nil
	}
	return &symbolCategory
}

// GetSymbolCategoryByID returns the full SymbolCategory object for a given symbol category ID
func (s *service) GetSymbolCategoryByID(ctx context.Context, id int) *models.SymbolCategory {
	key := symbolCategoryByIDKeyPrefix + strconv.Itoa(id)
	var symbolCategory models.SymbolCategory
	if err := s.GetJSON(ctx, key, &symbolCategory); err != nil {
		return nil
	}
	return &symbolCategory
}

// DeleteSymbolCategory removes a symbol category from the cache by both name and ID
func (s *service) DeleteSymbolCategory(ctx context.Context, name string, id int) error {
	nameKey := symbolCategoryByNameKeyPrefix + name
	idKey := symbolByIDKeyPrefix + strconv.Itoa(id)

	if err := s.Delete(ctx, nameKey, idKey); err != nil {
		return fmt.Errorf("failed to delete symbol from cache: %w", err)
	}
	return nil
}

// SetAllSymbolCategories caches the entire symbol categories array + individual symbol categories (never expires)
func (s *service) SetAllSymbolCategories(ctx context.Context, symbolCategories []models.SymbolCategory) error {
	if err := s.Set(ctx, symbolCategoriesAllKey, symbolCategories, 0); err != nil {
		return fmt.Errorf("failed to cache all symbol categories: %w", err)
	}
	// Also cache individual symbol categories for name/ID lookups
	for _, symbolCategory := range symbolCategories {
		_ = s.SetSymbolCategory(ctx, symbolCategory)
	}
	return nil
}

// GetAllSymbolCategories retrieves the cached symbol categories array
func (s *service) GetAllSymbolCategories(ctx context.Context) []models.SymbolCategory {
	var symbolCategories []models.SymbolCategory
	if err := s.GetJSON(ctx, symbolCategoriesAllKey, &symbolCategories); err != nil {
		return nil
	}
	return symbolCategories
}
