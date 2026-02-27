package params

import (
	"centroid-pricing/internal/cache"
	"centroid-pricing/internal/models"
	utils "centroid-pricing/internal/utility"
	"context"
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
		// if accountID == 33 && symbolID == 5 {
		// 	utils.LogInfo("ParamsResolver: Cache hit for account=%d symbol=%d params=%v", accountID, symbolID, params)
		// }
		return params
	}

	// Cache miss - fetch from API
	// utils.LogInfo("[ParamsResolver] Cache miss for account=%d symbol=%d, fetching from API", accountID, symbolID)

	apiParams, err := r.client.GetResolvedParams(ctx, accountID, symbolID)
	if err != nil {
		utils.LogError("[ParamsResolver] API fetch failed for account=%d symbol=%d: %v", accountID, symbolID, err)
		return nil
	}

	// if accountID == 33 && symbolID == 5 {
	// 	utils.LogInfo("[ParamsResolver] Successfully fetched params for account=%d symbol=%d, params=%v", accountID, symbolID, apiParams)
	// }
	return apiParams
}
