package cache

import (
	"centroid-pricing/internal/models"
	"context"
	"fmt"
	"strconv"
)

// ============================================
// Redis Key Prefixes for Account Parameters
// ============================================
const (
	// Group-level keys (populated at startup)
	grpSymCatParamKeyPrefix = "grp_sym_cat_param:" // grp_sym_cat_param:{group_id}:{category_id}
	grpSymParamKeyPrefix    = "grp_sym_param:"     // grp_sym_param:{group_id}:{symbol_id}

	// Account-level keys (populated on login)
	accountKeyPrefix       = "account:"            // account:{account_id}
	accountParamKeyPrefix  = "account_param:"      // account_param:{account_id}
	accountSymParamPrefix  = "account_sym_param:"  // account_sym_param:{account_id}:{symbol_id}
	accountSymParamsAllKey = "account_sym_params:" // account_sym_params:{account_id} → []AccountSymbolParameter

	// Resolved/flattened keys (computed on login)
	resolvedParamsPrefix = "resolved_params:" // resolved_params:{account_id}:{symbol_id}
)

// ============================================
// Group-Level Cache Operations (Startup)
// ============================================

// SetAccountGroupSymbolCategoryParam caches account group symbol category params
func (s *service) SetAccountGroupSymbolCategoryParam(ctx context.Context, groupID, categoryID int, param *models.AccountGroupSymbolCategoryParam) error {
	key := fmt.Sprintf("%s%d:%d", grpSymCatParamKeyPrefix, groupID, categoryID)
	return s.Set(ctx, key, param, 0)
}

// GetAccountGroupSymbolCategoryParam retrieves account group symbol category params
func (s *service) GetAccountGroupSymbolCategoryParam(ctx context.Context, groupID, categoryID int) *models.AccountGroupSymbolCategoryParam {
	key := fmt.Sprintf("%s%d:%d", grpSymCatParamKeyPrefix, groupID, categoryID)
	var param models.AccountGroupSymbolCategoryParam
	if err := s.GetJSON(ctx, key, &param); err != nil {
		return nil
	}
	return &param
}

// SetSymbolGroupParam caches symbol group params (symbol_group + symbol_group_param joined)
func (s *service) SetSymbolGroupParam(ctx context.Context, groupID, symbolID int, param *models.AccountGroupSymbolParam) error {
	key := fmt.Sprintf("%s%d:%d", grpSymParamKeyPrefix, groupID, symbolID)
	return s.Set(ctx, key, param, 0)
}

// GetSymbolGroupParam retrieves symbol group params
func (s *service) GetSymbolGroupParam(ctx context.Context, groupID, symbolID int) *models.AccountGroupSymbolParam {
	key := fmt.Sprintf("%s%d:%d", grpSymParamKeyPrefix, groupID, symbolID)
	var param models.AccountGroupSymbolParam
	if err := s.GetJSON(ctx, key, &param); err != nil {
		return nil
	}
	return &param
}

// ============================================
// Account-Level Cache Operations (Login)
// ============================================

// SetAccount caches the account data
func (s *service) SetAccount(ctx context.Context, account *models.Account) error {
	key := accountKeyPrefix + strconv.Itoa(account.ID)
	return s.Set(ctx, key, account, 0)
}

// GetAccount retrieves the cached account
func (s *service) GetAccount(ctx context.Context, accountID int) *models.Account {
	key := accountKeyPrefix + strconv.Itoa(accountID)
	var account models.Account
	if err := s.GetJSON(ctx, key, &account); err != nil {
		return nil
	}
	return &account
}

// SetAccountParameter caches account-level parameters
func (s *service) SetAccountParameter(ctx context.Context, param *models.AccountParameter) error {
	key := accountParamKeyPrefix + strconv.Itoa(param.AccountID)
	return s.Set(ctx, key, param, 0)
}

// GetAccountParameter retrieves cached account parameters
func (s *service) GetAccountParameter(ctx context.Context, accountID int) *models.AccountParameter {
	key := accountParamKeyPrefix + strconv.Itoa(accountID)
	var param models.AccountParameter
	if err := s.GetJSON(ctx, key, &param); err != nil {
		return nil
	}
	return &param
}

// SetAccountSymbolParameter caches a single account+symbol parameter
func (s *service) SetAccountSymbolParameter(ctx context.Context, param *models.AccountSymbolParameter) error {
	key := fmt.Sprintf("%s%d:%d", accountSymParamPrefix, param.AccountID, param.SymbolID)
	return s.Set(ctx, key, param, 0)
}

// GetAccountSymbolParameter retrieves a single account+symbol parameter
func (s *service) GetAccountSymbolParameter(ctx context.Context, accountID, symbolID int) *models.AccountSymbolParameter {
	key := fmt.Sprintf("%s%d:%d", accountSymParamPrefix, accountID, symbolID)
	var param models.AccountSymbolParameter
	if err := s.GetJSON(ctx, key, &param); err != nil {
		return nil
	}
	return &param
}

// SetAccountSymbolParameters caches all symbol parameters for an account
func (s *service) SetAccountSymbolParameters(ctx context.Context, accountID int, params []models.AccountSymbolParameter) error {
	key := accountSymParamsAllKey + strconv.Itoa(accountID)
	return s.Set(ctx, key, params, 0)
}

// GetAccountSymbolParameters retrieves all cached symbol parameters for an account
func (s *service) GetAccountSymbolParameters(ctx context.Context, accountID int) []models.AccountSymbolParameter {
	key := accountSymParamsAllKey + strconv.Itoa(accountID)
	var params []models.AccountSymbolParameter
	if err := s.GetJSON(ctx, key, &params); err != nil {
		return nil
	}
	return params
}

// ============================================
// Resolved Parameters Cache Operations
// ============================================

// SetResolvedParams caches the resolved/flattened parameters for account+symbol
func (s *service) SetResolvedParams(ctx context.Context, params *models.ResolvedAccountParams) error {
	key := fmt.Sprintf("%s%d:%d", resolvedParamsPrefix, params.AccountID, params.SymbolID)
	return s.Set(ctx, key, params, 0)
}

// GetResolvedParams retrieves the resolved/flattened parameters for account+symbol
func (s *service) GetResolvedParams(ctx context.Context, accountID, symbolID int) *models.ResolvedAccountParams {
	key := fmt.Sprintf("%s%d:%d", resolvedParamsPrefix, accountID, symbolID)
	var params models.ResolvedAccountParams
	if err := s.GetJSON(ctx, key, &params); err != nil {
		return nil
	}
	return &params
}

// ============================================
// Cache Cleanup Operations (Logout)
// ============================================

// DeleteAccountCache removes all cached data for an account (call on logout)
func (s *service) DeleteAccountCache(ctx context.Context, accountID int) error {
	// Delete account data
	accountKey := accountKeyPrefix + strconv.Itoa(accountID)
	paramKey := accountParamKeyPrefix + strconv.Itoa(accountID)
	allSymParamsKey := accountSymParamsAllKey + strconv.Itoa(accountID)

	// Delete main account keys
	if err := s.Delete(ctx, accountKey, paramKey, allSymParamsKey); err != nil {
		return err
	}

	// Delete individual symbol params and resolved params using pattern matching
	// Note: This uses SCAN to find matching keys - more efficient than storing key list
	pattern := fmt.Sprintf("%s%d:*", accountSymParamPrefix, accountID)
	if err := s.deleteByPattern(ctx, pattern); err != nil {
		return err
	}

	resolvedPattern := fmt.Sprintf("%s%d:*", resolvedParamsPrefix, accountID)
	return s.deleteByPattern(ctx, resolvedPattern)
}

// deleteByPattern deletes all keys matching a pattern using SCAN
func (s *service) deleteByPattern(ctx context.Context, pattern string) error {
	var cursor uint64
	for {
		keys, nextCursor, err := s.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return err
		}

		if len(keys) > 0 {
			if err := s.client.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	return nil
}
