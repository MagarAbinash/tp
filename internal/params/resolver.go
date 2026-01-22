package params

import (
	"centroid-pricing/internal/cache"
	"centroid-pricing/internal/models"
	"context"
	"log"
)

// Resolver defines the interface for resolving account parameters
// It implements cache-first, API-fallback logic
type Resolver interface {
	GetResolvedParams(ctx context.Context, accountID, symbolID int) *models.ResolvedAccountParams
}

// resolver implements the Resolver interface
type resolver struct {
	cache  cache.Service
	client Client
}

// NewResolver creates a new params resolver with cache and API client
func NewResolver(cacheService cache.Service, apiClient Client) Resolver {
	return &resolver{
		cache:  cacheService,
		client: apiClient,
	}
}

// GetResolvedParams retrieves resolved parameters with cache-first, API-fallback logic
//  1. Check Redis cache for resolved params
//  2. If cache hit → return immediately
//  3. If cache miss → call API to fetch params
//  4. Cache the result for future requests
//  5. Return the params (or nil if API also fails)
func (r *resolver) GetResolvedParams(ctx context.Context, accountID, symbolID int) *models.ResolvedAccountParams {
	// Try cache first
	params := r.cache.GetResolvedParams(ctx, accountID, symbolID)
	if params != nil {
		return params
	}

	// Cache miss - fetch from API
	log.Printf("[ParamsResolver] Cache miss for account=%d symbol=%d, fetching from API", accountID, symbolID)

	apiParams, err := r.client.GetResolvedParams(ctx, accountID, symbolID)
	if err != nil {
		log.Printf("[ParamsResolver] API fetch failed for account=%d symbol=%d: %v", accountID, symbolID, err)
		return nil
	}

	// Cache the result for future requests
	if err := r.cache.SetResolvedParams(ctx, apiParams); err != nil {
		log.Printf("[ParamsResolver] Failed to cache params for account=%d symbol=%d: %v", accountID, symbolID, err)
		// Still return the params even if caching failed
	}

	log.Printf("[ParamsResolver] Successfully fetched and cached params for account=%d symbol=%d", accountID, symbolID)
	return apiParams
}
