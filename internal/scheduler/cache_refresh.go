package scheduler

import (
	"centroid-pricing/internal/cache"
	"centroid-pricing/internal/database"
	"centroid-pricing/internal/models"
	"context"
	"log"

	"github.com/robfig/cron/v3"
)

// CacheRefreshScheduler handles scheduled cache refresh operations
type CacheRefreshScheduler struct {
	cron  *cron.Cron
	cache cache.Service
	db    database.Service
}

// NewCacheRefreshScheduler creates a new cache refresh scheduler
func NewCacheRefreshScheduler(cache cache.Service, db database.Service) *CacheRefreshScheduler {
	return &CacheRefreshScheduler{
		cron:  cron.New(),
		cache: cache,
		db:    db,
	}
}

// Start begins the scheduled cache refresh
// Cron expression: "0 4 * * *" = At 04:00 AM every day
func (s *CacheRefreshScheduler) Start() error {
	// Schedule cache refresh at 4:00 AM daily
	_, err := s.cron.AddFunc("0 4 * * *", func() {
		log.Println("[Cache Scheduler] Starting scheduled cache refresh...")
		s.RefreshCache()
		log.Println("[Cache Scheduler] Cache refresh completed")
	})
	if err != nil {
		return err
	}

	s.cron.Start()
	log.Println("[Cache Scheduler] Started - will refresh cache daily at 4:00 AM")
	return nil
}

// Stop stops the scheduler gracefully
func (s *CacheRefreshScheduler) Stop() context.Context {
	return s.cron.Stop()
}

// RefreshCache reloads symbols and categories from database into Redis cache
func (s *CacheRefreshScheduler) RefreshCache() {
	ctx := context.Background()

	// Refresh symbols
	s.refreshSymbols(ctx)

	// Refresh symbol categories
	s.refreshCategories(ctx)
}

func (s *CacheRefreshScheduler) refreshSymbols(ctx context.Context) {
	symbols, err := s.db.GetSymbols()
	if err != nil {
		log.Printf("[Cache Scheduler] Warning: Failed to load symbols from DB: %v", err)
		return
	}

	if len(symbols) == 0 {
		log.Println("[Cache Scheduler] No symbols found in database")
		return
	}

	if err := s.cache.SetAllSymbols(ctx, symbols); err != nil {
		log.Printf("[Cache Scheduler] Warning: Failed to cache symbols: %v", err)
		return
	}

	log.Printf("[Cache Scheduler] Refreshed %d symbols in Redis", len(symbols))
}

func (s *CacheRefreshScheduler) refreshCategories(ctx context.Context) {
	categories, err := s.db.GetSymbolCategories()
	if err != nil {
		log.Printf("[Cache Scheduler] Warning: Failed to load symbol categories from DB: %v", err)
		return
	}

	if len(categories) == 0 {
		log.Println("[Cache Scheduler] No symbol categories found in database")
		return
	}

	if err := s.cache.SetAllSymbolCategories(ctx, categories); err != nil {
		log.Printf("[Cache Scheduler] Warning: Failed to cache symbol categories: %v", err)
		return
	}

	log.Printf("[Cache Scheduler] Refreshed %d symbol categories in Redis", len(categories))
}

// RefreshSymbol refreshes a single symbol in the cache
func (s *CacheRefreshScheduler) RefreshSymbol(ctx context.Context, symbol models.Symbol) error {
	return s.cache.SetSymbol(ctx, symbol)
}

// RefreshCategory refreshes a single category in the cache
func (s *CacheRefreshScheduler) RefreshCategory(ctx context.Context, category models.SymbolCategory) error {
	return s.cache.SetSymbolCategory(ctx, category)
}
