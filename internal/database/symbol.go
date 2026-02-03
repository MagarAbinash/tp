package database

import (
	"centroid-pricing/internal/models"
	"database/sql"
	"errors"
	"time"
)

// Symbol Category
func (s *service) GetSymbolCategories() ([]models.SymbolCategory, error) {
	var res []models.SymbolCategory

	query := `SELECT * FROM symbol_category`

	rows, err := s.db.Query(query)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var category models.SymbolCategory
		if err := rows.Scan(&category.ID, &category.Category, &category.Description,
			&category.Leverage, &category.Commission, &category.Markup, &category.Slippage,
			&category.LongSwap, &category.ShortSwap, &category.CreatedAt, &category.ArchivedAt); err != nil {
			return nil, err
		}
		res = append(res, category)
	}
	return res, nil
}

func (s *service) GetSymbolCategoryByID(id int) (models.SymbolCategory, error) {
	var category models.SymbolCategory

	query := `SELECT * FROM symbol_category WHERE id = ?`

	if err := s.db.QueryRow(query, id).Scan(&category.ID, &category.Category, &category.Description,
		&category.Leverage, &category.Commission, &category.Markup, &category.Slippage,
		&category.LongSwap, &category.ShortSwap, &category.CreatedAt, &category.ArchivedAt); err != nil {
		return category, err
	}
	return category, nil
}

// SymbolRepository interface for symbol repository
func (s *service) GetSymbols() ([]models.Symbol, error) {
	var res []models.Symbol

	query := `SELECT s.*, COALESCE(mb.close_bid, 0) as previous_closing FROM symbol s 
	LEFT JOIN ( 
		SELECT close_bid, symbol_id from minute_bars 
		WHERE timestamp < ? 
		ORDER BY timestamp 
		DESC LIMIT 1
	) mb on s.id = mb.symbol_id`

	// Use today's date at 4:00 AM UTC
	now := time.Now().UTC()
	today4AM := time.Date(now.Year(), now.Month(), now.Day(), 4, 0, 0, 0, time.UTC)
	rows, err := s.db.Query(query, today4AM)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var symbol models.Symbol
		if err := rows.Scan(&symbol.ID, &symbol.Symbol, &symbol.CategoryID, &symbol.Description,
			&symbol.ContractSize, &symbol.Digit, &symbol.QuoteCCY, &symbol.MinLot, &symbol.MaxLot,
			&symbol.LotStep, &symbol.TradingHours, &symbol.CreatedAt, &symbol.UpdatedAt, &symbol.ArchivedAt, &symbol.PreviousClosing); err != nil {
			return nil, err
		}
		symbol.SymbolID = symbol.ID
		res = append(res, symbol)
	}
	return res, nil
}

func (s *service) GetSymbolByID(id int) (models.Symbol, error) {
	var symbol models.Symbol

	query := `SELECT s.*, COALESCE(mb.close_bid, 0) as previous_closing FROM symbol s 
	LEFT JOIN minute_bars mb ON s.id = mb.symbol_id AND mb.timestamp < ?
	WHERE s.id = ?
	ORDER BY mb.timestamp DESC
	LIMIT 1`

	// Use today's date at 4:00 AM UTC
	now := time.Now().UTC()
	now4AM := time.Date(now.Year(), now.Month(), now.Day(), 4, 0, 0, 0, time.UTC)

	if err := s.db.QueryRow(query, now4AM, id).Scan(&symbol.ID, &symbol.Symbol, &symbol.CategoryID, &symbol.Description,
		&symbol.ContractSize, &symbol.Digit, &symbol.QuoteCCY, &symbol.MinLot, &symbol.MaxLot,
		&symbol.LotStep, &symbol.TradingHours, &symbol.CreatedAt, &symbol.UpdatedAt, &symbol.ArchivedAt, &symbol.PreviousClosing); err != nil {
		return symbol, err
	}
	symbol.SymbolID = symbol.ID
	return symbol, nil
}

func (s *service) GetCategorySymbols(categoryID int) ([]models.Symbol, error) {
	var res []models.Symbol

	query := `SELECT s.*, COALESCE(mb.close_bid, 0) as previous_closing FROM symbol s 
	LEFT JOIN ( 
		SELECT close_bid, symbol_id from minute_bars 
		WHERE timestamp < ? 
		ORDER BY timestamp 
		DESC LIMIT 1
	) mb on s.id = mb.symbol_id
	WHERE s.category_id = ?`

	// Use today's date at 4:00 AM UTC
	now := time.Now().UTC()
	today4AM := time.Date(now.Year(), now.Month(), now.Day(), 4, 0, 0, 0, time.UTC)
	rows, err := s.db.Query(query, today4AM, categoryID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var symbol models.Symbol
		if err := rows.Scan(&symbol.ID, &symbol.Symbol, &symbol.CategoryID, &symbol.Description,
			&symbol.ContractSize, &symbol.Digit, &symbol.QuoteCCY, &symbol.MinLot, &symbol.MaxLot,
			&symbol.LotStep, &symbol.TradingHours, &symbol.CreatedAt, &symbol.UpdatedAt, &symbol.ArchivedAt, &symbol.PreviousClosing); err != nil {
			return nil, err
		}
		symbol.SymbolID = symbol.ID
		res = append(res, symbol)
	}
	return res, nil
}
