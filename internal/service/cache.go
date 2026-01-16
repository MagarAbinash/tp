package service

import (
	"centroid-pricing/internal/cache"
	"centroid-pricing/internal/database"
	"context"
	"log"
)

// PrePopulateCache loads symbols and categories from database into Redis cache at startup
func PrePopulateCache(db database.Service, c cache.Service) {
	ctx := context.Background()

	// Load and cache symbols
	symbols, err := db.GetSymbols()
	if err != nil {
		log.Printf("[Cache] Warning: Failed to load symbols from DB: %v", err)
	} else if len(symbols) > 0 {
		if err := c.SetAllSymbols(ctx, symbols); err != nil {
			log.Printf("[Cache] Warning: Failed to cache symbols: %v", err)
		} else {
			log.Printf("[Cache] Pre-populated %d symbols into Redis", len(symbols))
		}
	}

	// Load and cache symbol categories
	categories, err := db.GetSymbolCategories()
	if err != nil {
		log.Printf("[Cache] Warning: Failed to load symbol categories from DB: %v", err)
	} else if len(categories) > 0 {
		if err := c.SetAllSymbolCategories(ctx, categories); err != nil {
			log.Printf("[Cache] Warning: Failed to cache symbol categories: %v", err)
		} else {
			log.Printf("[Cache] Pre-populated %d symbol categories into Redis", len(categories))
		}
	}
}
