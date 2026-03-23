package database

import (
	"centroid-pricing/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

func (s *service) CreateSymbolCategories(category models.SymbolCategory) (models.SymbolCategory, error) {
	query := `INSERT INTO symbol_category (category, description, leverage, commission, markup, slippage, long_swap, short_swap) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := s.db.Exec(query, category.Category, category.Description, category.Leverage, category.Commission, category.Markup, category.Slippage, category.LongSwap, category.ShortSwap)
	if err != nil {
		return category, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return category, err
	}

	category.ID = int(id)
	return category, nil
}

func (s *service) UpdateSymbolCategories(category models.SymbolCategory) (models.SymbolCategory, error) {
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return category, err
	}
	defer tx.Rollback()

	query := `UPDATE symbol_category SET category = ?, description = ?, leverage = ?, commission = ?, markup = ?, slippage = ?, long_swap = ?, short_swap = ? WHERE id = ?`
	_, err = tx.Exec(query, category.Category, category.Description, category.Leverage, category.Commission, category.Markup, category.Slippage, category.LongSwap, category.ShortSwap, category.ID)
	if err != nil {
		return category, err
	}

	// Archive old parameters for all unarchived symbols in this category
	archiveParamQuery := `UPDATE symbol_parameter SET archived_at = ? WHERE category_id = ? AND archived_at IS NULL`
	now := time.Now().UTC()
	_, err = tx.Exec(archiveParamQuery, now, category.ID)
	if err != nil {
		return category, err
	}

	// Bulk insert new parameters for all unarchived symbols in this category
	insertParamQuery := `
		INSERT INTO symbol_parameter (symbol_id, category_id, leverage, commission, markup, slippage, long_swap, short_swap)
		SELECT id, ?, ?, ?, ?, ?, ?, ?
		FROM symbol
		WHERE category_id = ? AND archived_at IS NULL
	`
	_, err = tx.Exec(insertParamQuery, category.ID, category.Leverage, category.Commission, category.Markup, category.Slippage, category.LongSwap, category.ShortSwap, category.ID)
	if err != nil {
		return category, err
	}

	if err := tx.Commit(); err != nil {
		return category, err
	}

	return category, nil
}

func (s *service) ArchiveSymbolCategories(id int) (models.SymbolCategory, error) {
	query := `UPDATE symbol_category SET archived_at = ? WHERE id = ?`

	_, err := s.db.Exec(query, time.Now().UTC(), id)
	if err != nil {
		return models.SymbolCategory{}, err
	}
	return models.SymbolCategory{}, nil
}

// Symbol Category
func (s *service) GetSymbolCategories() ([]models.SymbolCategory, error) {
	var res []models.SymbolCategory

	query := `SELECT id, category, description, COALESCE(leverage, 1) AS leverage, 
	commission, markup, slippage, long_swap, short_swap, 
	created_at, archived_at FROM symbol_category WHERE archived_at IS NULL ORDER BY category ASC`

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

	query := `SELECT id, category, description, COALESCE(leverage, 1) AS leverage, 
	commission, markup, slippage, long_swap, short_swap, 
	created_at, archived_at FROM symbol_category WHERE id = ? AND archived_at IS NULL`

	if err := s.db.QueryRow(query, id).Scan(&category.ID, &category.Category, &category.Description,
		&category.Leverage, &category.Commission, &category.Markup, &category.Slippage,
		&category.LongSwap, &category.ShortSwap, &category.CreatedAt, &category.ArchivedAt); err != nil {
		return category, err
	}
	return category, nil
}

func (s *service) AddSymbolToCategory(symbols []models.SymbolAdmin) ([]models.SymbolAdmin, error) {
	if len(symbols) == 0 {
		return nil, fmt.Errorf("no symbols provided")
	}

	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	insertSymbolQuery := `INSERT INTO symbol (symbol, category_id, description, contract_size, digit, quote_ccy, min_lot, max_lot, lot_step, trading_hours, display_symbol) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	insertParamQuery := `INSERT INTO symbol_parameter (symbol_id, category_id, leverage, commission, markup, slippage, long_swap, short_swap) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	for i, symbol := range symbols {
		// Insert symbol
		result, err := tx.Exec(insertSymbolQuery, symbol.Symbol, symbol.CategoryID, symbol.Description, symbol.ContractSize, symbol.Digit, symbol.QuoteCCY, symbol.MinLot, symbol.MaxLot, symbol.LotStep, symbol.TradingHours, symbol.DisplaySymbol)
		if err != nil {
			return nil, err
		}

		newID, err := result.LastInsertId()
		if err != nil {
			return nil, err
		}
		symbols[i].ID = int(newID)

		// Insert symbol parameter
		_, err = tx.Exec(insertParamQuery, newID, symbol.CategoryID, symbol.Leverage, symbol.Commission,
			symbol.Markup, symbol.Slippage, symbol.LongSwap, symbol.ShortSwap)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return symbols, nil
}

func (s *service) InsertSymbols(symbols []models.SymbolSeed) error {
	if len(symbols) == 0 {
		return fmt.Errorf("no symbols provided")
	}

	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	checkQuery := `SELECT id FROM symbol WHERE symbol = ? LIMIT 1`
	insertSymbolQuery := `INSERT INTO symbol (symbol, category_id, description, contract_size, digit, quote_ccy, min_lot, max_lot, lot_step, trading_hours, display_symbol) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	updateSymbolQuery := `UPDATE symbol SET category_id = ?, description = ?, contract_size = ?, digit = ?, quote_ccy = ?, min_lot = ?, max_lot = ?, lot_step = ?, trading_hours = ?, display_symbol = ? WHERE id = ?`

	for _, symbol := range symbols {
		var existingID int
		err := tx.QueryRow(checkQuery, symbol.Symbol).Scan(&existingID)

		if err != nil && err != sql.ErrNoRows {
			return err
		}

		if err == nil && existingID > 0 {
			// Update
			_, err = tx.Exec(updateSymbolQuery, symbol.CategoryID, symbol.Description, symbol.ContractSize, symbol.Digit, symbol.QuoteCcy, symbol.MinLot, symbol.MaxLot, symbol.LotStep, symbol.TradingHours, symbol.Symbol, existingID)
			if err != nil {
				return err
			}
		} else {
			// Insert
			_, err = tx.Exec(insertSymbolQuery, symbol.Symbol, symbol.CategoryID, symbol.Description, symbol.ContractSize, symbol.Digit, symbol.QuoteCcy, symbol.MinLot, symbol.MaxLot, symbol.LotStep, symbol.TradingHours, symbol.Symbol)
			if err != nil {
				return err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

func (s *service) DeleteSymbolFromCategory(symbolIDs []int, categoryID int) error {
	if len(symbolIDs) == 0 {
		return fmt.Errorf("no symbol IDs provided")
	}

	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Build placeholders for IN clause
	placeholders := strings.Repeat("?,", len(symbolIDs))
	placeholders = strings.TrimSuffix(placeholders, ",")

	// Archive symbol category relations
	query := fmt.Sprintf(`UPDATE symbol SET archived_at = ? WHERE id IN (%s) AND category_id = %d AND archived_at IS NULL`, placeholders, categoryID)
	args := []interface{}{time.Now()}
	for _, id := range symbolIDs {
		args = append(args, id)
	}

	result, err := tx.Exec(query, args...)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("symbol with ID not found")
	}

	// Archive symbol parameters
	querySymbolParam := fmt.Sprintf(`UPDATE symbol_parameter SET archived_at = ? WHERE symbol_id IN (%s) AND category_id = %d AND archived_at IS NULL`, placeholders, categoryID)
	argsSymbolParam := []interface{}{time.Now()}
	for _, id := range symbolIDs {
		argsSymbolParam = append(argsSymbolParam, id)
	}

	resultSymbolParam, err := tx.Exec(querySymbolParam, argsSymbolParam...)
	if err != nil {
		return err
	}
	rowsAffectedSymbolParam, err := resultSymbolParam.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffectedSymbolParam == 0 {
		return fmt.Errorf("symbol parameter with ID not found")
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// SymbolRepository interface for symbol repository
func (s *service) GetSymbols() ([]models.Symbol, error) {
	var res []models.Symbol

	query := `SELECT s.id, s.symbol, s.description, s.contract_size, s.digit, s.quote_ccy, s.min_lot, s.max_lot, sc.category, 
		CASE WHEN s.digit = 2 OR s.digit = 3 THEN 0.01 ELSE 0.0001 END as pip_value,
		s.lot_step, s.trading_hours, s.created_at, s.updated_at, COALESCE(s.category_id, 0) as category_id, COALESCE(mb.close_bid, 0) as previous_closing, COALESCE(mb.close_ask, 0) as previous_closing_ask
	FROM symbol s 
	INNER JOIN symbol_category sc on s.category_id = sc.id
	LEFT JOIN ( 
		SELECT close_bid, symbol_id, close_ask,
			ROW_NUMBER() OVER (PARTITION BY symbol_id ORDER BY timestamp DESC) AS rn
		FROM minute_bars 
		WHERE timestamp < ? 
	) mb ON s.id = mb.symbol_id AND mb.rn = 1
	WHERE s.archived_at IS NULL`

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
		if err := rows.Scan(&symbol.ID, &symbol.Symbol, &symbol.Description, &symbol.ContractSize, &symbol.Digit, &symbol.QuoteCCY, &symbol.MinLot, &symbol.MaxLot, &symbol.Category,
			&symbol.PipSize, &symbol.LotStep, &symbol.TradingHours, &symbol.CreatedAt, &symbol.UpdatedAt, &symbol.CategoryID, &symbol.LTPBid, &symbol.LTPAsk); err != nil {
			return nil, err
		}
		symbol.SymbolID = symbol.ID
		res = append(res, symbol)
	}
	return res, nil
}

func (s *service) GetSymbolByID(id int) (models.Symbol, error) {
	var symbol models.Symbol

	query := `SELECT s.id, s.symbol, s.description, s.contract_size, s.digit, s.quote_ccy, s.min_lot, s.max_lot, sc.category, 
		CASE WHEN s.digit = 1 THEN 0.1 WHEN s.digit = 2 OR s.digit = 3 THEN 0.01 ELSE 0.0001 END as pip_value,
		s.lot_step, s.trading_hours, s.created_at, s.updated_at, COALESCE(s.category_id, 0) as category_id, COALESCE(mb.close_bid, 0) as previous_closing, COALESCE(mb.close_ask, 0) as previous_closing_ask
	FROM symbol s 
	INNER JOIN symbol_category sc on s.category_id = sc.id
	LEFT JOIN minute_bars mb ON s.id = mb.symbol_id AND mb.timestamp < ?
	WHERE s.id = ? AND s.archived_at IS NULL
	ORDER BY mb.timestamp DESC
	LIMIT 1`

	// Use today's date at 4:00 AM UTC
	now := time.Now().UTC()
	now4AM := time.Date(now.Year(), now.Month(), now.Day(), 4, 0, 0, 0, time.UTC)

	if err := s.db.QueryRow(query, now4AM, id).Scan(&symbol.ID, &symbol.Symbol, &symbol.Description, &symbol.ContractSize, &symbol.Digit, &symbol.QuoteCCY, &symbol.MinLot, &symbol.MaxLot, &symbol.Category,
		&symbol.PipSize, &symbol.LotStep, &symbol.TradingHours, &symbol.CreatedAt, &symbol.UpdatedAt, &symbol.CategoryID, &symbol.LTPBid, &symbol.LTPAsk); err != nil {
		return symbol, err
	}
	symbol.SymbolID = symbol.ID
	return symbol, nil
}

func (s *service) GetCategorySymbols(categoryID int) ([]models.Symbol, error) {
	var res []models.Symbol

	query := `SELECT s.id, s.symbol, s.description, s.contract_size, s.digit, s.quote_ccy, s.min_lot, s.max_lot, sc.category, 
		CASE WHEN s.digit = 2 OR s.digit = 3 THEN 0.01 ELSE 0.0001 END as pip_value,
		s.lot_step, s.trading_hours, s.created_at, s.updated_at, COALESCE(s.category_id, 0) as category_id, COALESCE(mb.close_bid, 0) as previous_closing, COALESCE(mb.close_ask, 0) as previous_closing_ask
	FROM symbol s 
	INNER JOIN symbol_category sc on s.category_id = sc.id
	LEFT JOIN minute_bars mb ON s.id = mb.symbol_id AND mb.timestamp < ? 
		ORDER BY timestamp 
		DESC LIMIT 1
	) mb on s.id = mb.symbol_id
	WHERE s.category_id = ? AND s.archived_at IS NULL`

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
		if err := rows.Scan(&symbol.ID, &symbol.Symbol, &symbol.Description, &symbol.ContractSize, &symbol.Digit, &symbol.QuoteCCY, &symbol.MinLot, &symbol.MaxLot,
			&symbol.Category, &symbol.PipSize, &symbol.LotStep, &symbol.TradingHours, &symbol.CreatedAt, &symbol.UpdatedAt, &symbol.CategoryID, &symbol.LTPBid, &symbol.LTPAsk); err != nil {
			return nil, err
		}
		symbol.SymbolID = symbol.ID
		res = append(res, symbol)
	}
	return res, nil
}

// =======================
// Symbol FOR Admin only
// =======================

func (s *service) GetAdminSymbols() ([]models.SymbolAdmin, error) {
	var res []models.SymbolAdmin

	query := `SELECT s.id, s.symbol, s.category_id, s.description, s.contract_size, s.display_symbol,
		s.digit, s.quote_ccy, s.min_lot, s.max_lot, s.lot_step, s.trading_hours, s.created_at,
		s.updated_at, COALESCE(p.leverage, 1) AS leverage, COALESCE(p.commission, 0) AS commission,
		COALESCE(p.markup, 0) AS markup, COALESCE(p.slippage, 0) AS slippage,
		COALESCE(p.long_swap, 0) AS long_swap, COALESCE(p.short_swap, 0) AS short_swap
	FROM symbol s
	LEFT JOIN (
		SELECT *, 
			ROW_NUMBER() OVER (PARTITION BY symbol_id ORDER BY created_at DESC) AS rn
		FROM symbol_parameter
		WHERE archived_at IS NULL
	) p ON s.id = p.symbol_id AND p.rn = 1
	WHERE s.archived_at IS NULL`

	rows, err := s.db.Query(query)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var symbol models.SymbolAdmin
		if err := rows.Scan(&symbol.ID, &symbol.Symbol, &symbol.CategoryID, &symbol.Description, &symbol.ContractSize, &symbol.DisplaySymbol,
			&symbol.Digit, &symbol.QuoteCCY, &symbol.MinLot, &symbol.MaxLot, &symbol.LotStep, &symbol.TradingHours, &symbol.CreatedAt,
			&symbol.UpdatedAt, &symbol.Leverage, &symbol.Commission, &symbol.Markup, &symbol.Slippage, &symbol.LongSwap, &symbol.ShortSwap); err != nil {
			return nil, err
		}
		res = append(res, symbol)
	}
	return res, nil
}

func (s *service) GetAdminSymbolByID(id int) (models.SymbolAdmin, error) {
	var symbol models.SymbolAdmin

	query := `SELECT s.id, s.symbol, s.category_id, s.description, s.contract_size, s.display_symbol,
		s.digit, s.quote_ccy, s.min_lot, s.max_lot, s.lot_step, s.trading_hours, s.created_at,
		s.updated_at, COALESCE(p.leverage, 1) AS leverage, COALESCE(p.commission, 0) AS commission,
		COALESCE(p.markup, 0) AS markup, COALESCE(p.slippage, 0) AS slippage,
		COALESCE(p.long_swap, 0) AS long_swap, COALESCE(p.short_swap, 0) AS short_swap
	FROM symbol s
	LEFT JOIN (
		SELECT *, 
			ROW_NUMBER() OVER (PARTITION BY symbol_id ORDER BY created_at DESC) AS rn
		FROM symbol_parameter
		WHERE archived_at IS NULL
	) p ON s.id = p.symbol_id AND p.rn = 1
	WHERE s.id = ? AND s.archived_at IS NULL`

	if err := s.db.QueryRow(query, id).Scan(
		&symbol.ID, &symbol.Symbol, &symbol.CategoryID, &symbol.Description, &symbol.ContractSize, &symbol.DisplaySymbol,
		&symbol.Digit, &symbol.QuoteCCY, &symbol.MinLot, &symbol.MaxLot, &symbol.LotStep, &symbol.TradingHours, &symbol.CreatedAt,
		&symbol.UpdatedAt, &symbol.Leverage, &symbol.Commission, &symbol.Markup, &symbol.Slippage, &symbol.LongSwap, &symbol.ShortSwap); err != nil {
		return symbol, err
	}
	return symbol, nil
}

func (s *service) GetAdminCategorySymbols(categoryID int) ([]models.SymbolAdmin, error) {
	var res []models.SymbolAdmin

	query := `SELECT s.id, s.symbol, s.category_id, s.description, s.contract_size, s.display_symbol,
		s.digit, s.quote_ccy, s.min_lot, s.max_lot, s.lot_step, s.trading_hours, s.created_at,
		s.updated_at, COALESCE(p.leverage, 1) AS leverage, COALESCE(p.commission, 0) AS commission,
		COALESCE(p.markup, 0) AS markup, COALESCE(p.slippage, 0) AS slippage,
		COALESCE(p.long_swap, 0) AS long_swap, COALESCE(p.short_swap, 0) AS short_swap
	FROM symbol s
	LEFT JOIN (
		SELECT *, 
			ROW_NUMBER() OVER (PARTITION BY symbol_id ORDER BY created_at DESC) AS rn
		FROM symbol_parameter
		WHERE archived_at IS NULL
	) p ON s.id = p.symbol_id AND p.rn = 1
	WHERE s.category_id = ? AND s.archived_at IS NULL`

	rows, err := s.db.Query(query, categoryID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var symbol models.SymbolAdmin
		if err := rows.Scan(&symbol.ID, &symbol.Symbol, &symbol.CategoryID, &symbol.Description, &symbol.ContractSize, &symbol.DisplaySymbol,
			&symbol.Digit, &symbol.QuoteCCY, &symbol.MinLot, &symbol.MaxLot, &symbol.LotStep, &symbol.TradingHours, &symbol.CreatedAt,
			&symbol.UpdatedAt, &symbol.Leverage, &symbol.Commission, &symbol.Markup, &symbol.Slippage, &symbol.LongSwap, &symbol.ShortSwap); err != nil {
			return nil, err
		}
		res = append(res, symbol)
	}
	return res, nil
}

func (s *service) UpdateAdminSymbol(symbol models.SymbolAdmin) (*models.SymbolAdmin, error) {
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// update symbol
	updateQuery := `UPDATE symbol SET contract_size = ?, digit = ?, min_lot = ?, max_lot = ?, lot_step = ?, trading_hours = ?, display_symbol = ? WHERE id = ? AND archived_at IS NULL`
	_, err = tx.Exec(updateQuery, symbol.ContractSize, symbol.Digit, symbol.MinLot, symbol.MaxLot, symbol.LotStep, symbol.TradingHours, symbol.DisplaySymbol, symbol.ID)
	if err != nil {
		return nil, err
	}

	// update symbol parameter
	archiveQuery := `UPDATE symbol_parameter SET archived_at = ? WHERE symbol_id = ? AND category_id = ? AND archived_at IS NULL`
	_, err = tx.Exec(archiveQuery, time.Now(), symbol.ID, symbol.CategoryID)
	if err != nil {
		return nil, err
	}

	// insert new symbol parameter
	insertQuery := `INSERT INTO symbol_parameter (symbol_id, category_id, leverage, commission, markup, slippage, long_swap, short_swap) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	_, err = tx.Exec(insertQuery, symbol.ID, symbol.CategoryID, symbol.Leverage, symbol.Commission, symbol.Markup, symbol.Slippage, symbol.LongSwap, symbol.ShortSwap)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &symbol, nil
}

func (s *service) AddSymbolParameter(symbol models.SymbolAdmin) (*models.SymbolAdmin, error) {
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// archived previous symbol parameter if exists
	archiveQuery := `UPDATE symbol_parameter SET archived_at = ? WHERE symbol_id = ? AND category_id = ? AND archived_at IS NULL`
	_, err = tx.Exec(archiveQuery, time.Now(), symbol.ID, symbol.CategoryID)
	if err != nil {
		return nil, err
	}

	// insert new symbol parameter
	insertQuery := `INSERT INTO symbol_parameter (symbol_id, category_id, leverage, commission, markup, slippage, long_swap, short_swap) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	_, err = tx.Exec(insertQuery, symbol.ID, symbol.CategoryID, symbol.Leverage, symbol.Commission, symbol.Markup, symbol.Slippage, symbol.LongSwap, symbol.ShortSwap)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &symbol, nil
}

func (s *service) DeleteSymbolParam(id int) error {
	query := `UPDATE symbol_parameter SET archived_at = ? WHERE id = ?`
	_, err := s.db.Exec(query, time.Now(), id)
	if err != nil {
		return err
	}
	return nil
}
