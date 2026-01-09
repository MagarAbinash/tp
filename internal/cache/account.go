package cache

import (
	"centroid-pricing/internal/models"
	"context"
	"fmt"
	"strconv"
)

const (
	accountParamsKeyPrefix = "account:params:" // account:params:1001 → AccountParams JSON
)

// ============================================
// Account Parameter Caching
// ============================================

// GetAccountParams retrieves account parameters from Redis by account ID
func (s *service) GetAccountParams(ctx context.Context, accountID int) (*models.AccountParams, error) {
	key := accountParamsKeyPrefix + strconv.Itoa(accountID)
	var params models.AccountParams
	if err := s.GetJSON(ctx, key, &params); err != nil {
		return nil, fmt.Errorf("account params not found for account %d: %w", accountID, err)
	}
	return &params, nil
}

// SetAccountParams stores account parameters in Redis (never expires)
func (s *service) SetAccountParams(ctx context.Context, params models.AccountParams) error {
	key := accountParamsKeyPrefix + strconv.Itoa(params.AccountID)
	if err := s.Set(ctx, key, params, 0); err != nil {
		return fmt.Errorf("failed to cache account params for account %d: %w", params.AccountID, err)
	}
	return nil
}
