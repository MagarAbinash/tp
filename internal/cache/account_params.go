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
	grpSymGroupKeyPrefix    = "grp_sym_group:"     // grp_sym_group:{group_id}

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

// GetAccountGroupSymbolCategoryParam retrieves account group symbol category params
func (s *service) GetAccountGroupSymbolCategoryParam(ctx context.Context, groupID, categoryID int) *models.AccountGroupSymbolCategoryParam {
	key := fmt.Sprintf("%s%d:%d", grpSymCatParamKeyPrefix, groupID, categoryID)
	var param models.AccountGroupSymbolCategoryParam
	if err := s.GetJSON(ctx, key, &param); err != nil {
		return nil
	}
	return &param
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

// GetAccountParameter retrieves cached account parameters
func (s *service) GetAccountParameter(ctx context.Context, accountID int) *models.AccountParameter {
	key := accountParamKeyPrefix + strconv.Itoa(accountID)
	var param models.AccountParameter
	if err := s.GetJSON(ctx, key, &param); err != nil {
		return nil
	}
	return &param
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

// GetResolvedParams retrieves the resolved/flattened parameters for account+symbol
func (s *service) GetResolvedParams(ctx context.Context, accountID, symbolID int) *models.ResolvedAccountParams {
	key := fmt.Sprintf("%s%d:%d", resolvedParamsPrefix, accountID, symbolID)
	var params models.ResolvedAccountParams
	if err := s.GetJSON(ctx, key, &params); err != nil {
		return nil
	}
	return &params
}

func (s *service) GetAccountSymbolGroup(ctx context.Context, groupID int) []models.GroupSymbolCategory {
	key := fmt.Sprintf("%s%d", grpSymGroupKeyPrefix, groupID)
	var symbolGroup []models.GroupSymbolCategory
	if err := s.GetJSON(ctx, key, &symbolGroup); err != nil {
		return nil
	}
	return symbolGroup
}
