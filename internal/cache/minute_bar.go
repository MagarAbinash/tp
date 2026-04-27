package cache

import (
	"context"
	"fmt"
	"time"

	"centroid-pricing/internal/models"
)

// MinuteBarCache provides a Redis-backed caching layer over the database
// GetLastMinuteBar call to prevent database exhaustion during WebSocket broadcasts.
type MinuteBarCache struct {
	redis      Service
	ttl        time.Duration
	dbFallback func(ctx context.Context, symbolID int, timeframe string) (*models.MinuteBar, error)
}

// NewMinuteBarCache creates a new Redis-backed cache for minute bars.
func NewMinuteBarCache(redisService Service, fallback func(context.Context, int, string) (*models.MinuteBar, error), ttl time.Duration) *MinuteBarCache {
	return &MinuteBarCache{
		redis:      redisService,
		ttl:        ttl,
		dbFallback: fallback,
	}
}

// GetLastMinuteBar returns the minute bar from Redis if it exists,
// otherwise fetches from the fallback function and caches it.
func (c *MinuteBarCache) GetLastMinuteBar(ctx context.Context, symbolID int, timeframe string) (*models.MinuteBar, error) {
	key := fmt.Sprintf("minute_bar:%d:%s", symbolID, timeframe)

	// Check Redis cache first
	var cachedBar models.MinuteBar
	err := c.redis.GetJSON(ctx, key, &cachedBar)
	if err == nil {
		return &cachedBar, nil
	}

	// Cache miss or expired, use fallback
	bar, err := c.dbFallback(ctx, symbolID, timeframe)
	if err != nil {
		return nil, err
	}

	// Cache the result in Redis (fire-and-forget to avoid blocking)
	if bar != nil {
		go func(b *models.MinuteBar) {
			_ = c.redis.Set(context.Background(), key, b, c.ttl)
		}(bar)
	}

	return bar, nil
}
