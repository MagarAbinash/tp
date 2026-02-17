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
	query := `UPDATE symbol_category SET category = ?, description = ?, leverage = ?, commission = ?, markup = ?, slippage = ?, long_swap = ?, short_swap = ? WHERE id = ?`

	_, err := s.db.Exec(query, category.Category, category.Description, category.Leverage, category.Commission, category.Markup, category.Slippage, category.LongSwap, category.ShortSwap, category.ID)
	if err != nil {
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
	created_at, archived_at FROM symbol_category`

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
	created_at, archived_at FROM symbol_category WHERE id = ?`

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

	// Build bulk insert query for symbols
	querySymbol := `INSERT IGNORE INTO symbol_category_relation (symbol_id, category_id, contract_size, digit, min_lot, max_lot, lot_step, trading_hours) VALUES `
	var args []interface{}
	placeholders := []string{}

	for _, symbol := range symbols {
		placeholders = append(placeholders, "(?, ?, ?, ?, ?, ?, ?, ?)")
		args = append(args, symbol.ID, symbol.CategoryID, symbol.ContractSize, symbol.Digit, symbol.MinLot, symbol.MaxLot, symbol.LotStep, symbol.TradingHours)
	}

	querySymbol += strings.Join(placeholders, ", ")

	result, err := tx.Exec(querySymbol, args...)
	if err != nil {
		return nil, err
	}

	// Get the first inserted ID
	_, err = result.LastInsertId()
	if err != nil {
		return nil, err
	}

	// Archive previous symbol parameters for all symbols
	if len(symbols) > 0 {
		// Extract actual symbol IDs from the input
		symbolIDs := make([]interface{}, len(symbols))
		for i, symbol := range symbols {
			symbolIDs[i] = symbol.ID
		}

		archivePlaceholders := strings.Repeat("?,", len(symbolIDs))
		archivePlaceholders = strings.TrimSuffix(archivePlaceholders, ",")
		archiveQuery := fmt.Sprintf(`UPDATE symbol_parameter SET archived_at = ? WHERE symbol_id IN (%s) AND category_id = ? AND archived_at IS NULL`, archivePlaceholders)

		archiveArgs := []interface{}{time.Now()}
		archiveArgs = append(archiveArgs, symbolIDs...)
		archiveArgs = append(archiveArgs, symbols[0].CategoryID)

		_, err = tx.Exec(archiveQuery, archiveArgs...)
		if err != nil {
			return nil, err
		}
	}

	// Bulk insert symbol parameters
	insertSymbolParamQuery := `INSERT INTO symbol_parameter (symbol_id, category_id, leverage, commission, markup, slippage, long_swap, short_swap) VALUES `
	var paramArgs []interface{}
	paramPlaceholders := []string{}

	for _, symbol := range symbols {
		paramPlaceholders = append(paramPlaceholders, "(?, ?, ?, ?, ?, ?, ?, ?)")
		paramArgs = append(paramArgs, symbol.ID, symbol.CategoryID, symbol.Leverage, symbol.Commission,
			symbol.Markup, symbol.Slippage, symbol.LongSwap, symbol.ShortSwap)
	}

	insertSymbolParamQuery += strings.Join(paramPlaceholders, ", ")

	_, err = tx.Exec(insertSymbolParamQuery, paramArgs...)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return symbols, nil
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
	query := fmt.Sprintf(`UPDATE symbol_category_relation SET archived_at = ? WHERE symbol_id IN (%s) AND category_id = %d AND archived_at IS NULL`, placeholders, categoryID)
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

	query := `SELECT s.id, s.symbol, s.description, COALESCE(scr.contract_size, 100000), COALESCE(scr.digit, 5), s.quote_ccy, COALESCE(scr.min_lot, 0.01), COALESCE(scr.max_lot, 100.00), 
		COALESCE(scr.lot_step, 0.01), scr.trading_hours, s.created_at, s.updated_at, COALESCE(scr.category_id, 0) as category_id, COALESCE(mb.close_bid, 0) as previous_closing 
	FROM symbol s 
	LEFT JOIN symbol_category_relation scr ON s.id = scr.symbol_id AND scr.archived_at IS NULL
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
		if err := rows.Scan(&symbol.ID, &symbol.Symbol, &symbol.Description, &symbol.ContractSize, &symbol.Digit, &symbol.QuoteCCY, &symbol.MinLot, &symbol.MaxLot,
			&symbol.LotStep, &symbol.TradingHours, &symbol.CreatedAt, &symbol.UpdatedAt, &symbol.CategoryID, &symbol.PreviousClosing); err != nil {
			return nil, err
		}
		symbol.SymbolID = symbol.ID
		res = append(res, symbol)
	}
	return res, nil
}

func (s *service) GetSymbolByID(id int) (models.Symbol, error) {
	var symbol models.Symbol

	query := `SELECT s.id, s.symbol, s.description, COALESCE(scr.contract_size, 100000), COALESCE(scr.digit, 5), s.quote_ccy, COALESCE(scr.min_lot, 0.01), COALESCE(scr.max_lot, 100.00), 
		COALESCE(scr.lot_step, 0.01), scr.trading_hours, s.created_at, s.updated_at, COALESCE(scr.category_id, 0) as category_id, COALESCE(mb.close_bid, 0) as previous_closing 
	FROM symbol s 
	LEFT JOIN symbol_category_relation scr ON s.id = scr.symbol_id AND scr.archived_at IS NULL
	LEFT JOIN minute_bars mb ON s.id = mb.symbol_id AND mb.timestamp < ?
	WHERE s.id = ?
	ORDER BY mb.timestamp DESC
	LIMIT 1`

	// Use today's date at 4:00 AM UTC
	now := time.Now().UTC()
	now4AM := time.Date(now.Year(), now.Month(), now.Day(), 4, 0, 0, 0, time.UTC)

	if err := s.db.QueryRow(query, now4AM, id).Scan(&symbol.ID, &symbol.Symbol, &symbol.Description, &symbol.ContractSize, &symbol.Digit, &symbol.QuoteCCY, &symbol.MinLot, &symbol.MaxLot,
		&symbol.LotStep, &symbol.TradingHours, &symbol.CreatedAt, &symbol.UpdatedAt, &symbol.CategoryID, &symbol.PreviousClosing); err != nil {
		return symbol, err
	}
	symbol.SymbolID = symbol.ID
	return symbol, nil
}

func (s *service) GetCategorySymbols(categoryID int) ([]models.Symbol, error) {
	var res []models.Symbol

	query := `SELECT s.id, s.symbol, s.description, scr.contract_size, scr.digit, s.quote_ccy, scr.min_lot, scr.max_lot, 
		scr.lot_step, scr.trading_hours, s.created_at, s.updated_at, COALESCE(scr.category_id, 0) as category_id, COALESCE(mb.close_bid, 0) as previous_closing 
	FROM symbol s 
	INNER JOIN symbol_category_relation scr ON s.id = scr.symbol_id AND scr.archived_at IS NULL
	LEFT JOIN ( 
		SELECT close_bid, symbol_id from minute_bars 
		WHERE timestamp < ? 
		ORDER BY timestamp 
		DESC LIMIT 1
	) mb on s.id = mb.symbol_id
	WHERE scr.category_id = ?`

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
			&symbol.LotStep, &symbol.TradingHours, &symbol.CreatedAt, &symbol.UpdatedAt, &symbol.CategoryID, &symbol.PreviousClosing); err != nil {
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

	query := `SELECT s.id, s.symbol, scr.category_id, s.description, scr.contract_size,
		scr.digit, s.quote_ccy, scr.min_lot, scr.max_lot, scr.lot_step, scr.trading_hours, s.created_at,
		s.updated_at, COALESCE(p.leverage, 1) AS leverage, COALESCE(p.commission, 0) AS commission,
		COALESCE(p.markup, 0) AS markup, COALESCE(p.slippage, 0) AS slippage,
		COALESCE(p.long_swap, 0) AS long_swap, COALESCE(p.short_swap, 0) AS short_swap
	FROM symbol s
	INNER JOIN symbol_category_relation scr ON s.id = scr.symbol_id AND scr.archived_at IS NULL
	LEFT JOIN (
		SELECT *, 
			ROW_NUMBER() OVER (PARTITION BY symbol_id ORDER BY created_at DESC) AS rn
		FROM symbol_parameter
		WHERE archived_at IS NULL
	) p ON s.id = p.symbol_id AND p.rn = 1`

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
		if err := rows.Scan(&symbol.ID, &symbol.Symbol, &symbol.CategoryID, &symbol.Description, &symbol.ContractSize,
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

	query := `SELECT s.id, s.symbol, scr.category_id, s.description, scr.contract_size,
		scr.digit, s.quote_ccy, scr.min_lot, scr.max_lot, scr.lot_step, scr.trading_hours, s.created_at,
		s.updated_at, COALESCE(p.leverage, 1) AS leverage, COALESCE(p.commission, 0) AS commission,
		COALESCE(p.markup, 0) AS markup, COALESCE(p.slippage, 0) AS slippage,
		COALESCE(p.long_swap, 0) AS long_swap, COALESCE(p.short_swap, 0) AS short_swap
	FROM symbol s
	INNER JOIN symbol_category_relation scr ON s.id = scr.symbol_id AND scr.archived_at IS NULL
	LEFT JOIN (
		SELECT *, 
			ROW_NUMBER() OVER (PARTITION BY symbol_id ORDER BY created_at DESC) AS rn
		FROM symbol_parameter
		WHERE archived_at IS NULL
	) p ON s.id = p.symbol_id AND p.rn = 1
	WHERE s.id = ?`

	if err := s.db.QueryRow(query, id).Scan(
		&symbol.ID, &symbol.Symbol, &symbol.CategoryID, &symbol.Description, &symbol.ContractSize,
		&symbol.Digit, &symbol.QuoteCCY, &symbol.MinLot, &symbol.MaxLot, &symbol.LotStep, &symbol.TradingHours, &symbol.CreatedAt,
		&symbol.UpdatedAt, &symbol.Leverage, &symbol.Commission, &symbol.Markup, &symbol.Slippage, &symbol.LongSwap, &symbol.ShortSwap); err != nil {
		return symbol, err
	}
	return symbol, nil
}

func (s *service) GetAdminCategorySymbols(categoryID int) ([]models.SymbolAdmin, error) {
	var res []models.SymbolAdmin

	query := `SELECT s.id, s.symbol, scr.category_id, s.description, scr.contract_size,
		scr.digit, s.quote_ccy, scr.min_lot, scr.max_lot, scr.lot_step, scr.trading_hours, s.created_at,
		s.updated_at, COALESCE(p.leverage, 1) AS leverage, COALESCE(p.commission, 0) AS commission,
		COALESCE(p.markup, 0) AS markup, COALESCE(p.slippage, 0) AS slippage,
		COALESCE(p.long_swap, 0) AS long_swap, COALESCE(p.short_swap, 0) AS short_swap
	FROM symbol s
	INNER JOIN symbol_category_relation scr ON s.id = scr.symbol_id AND scr.archived_at IS NULL
	LEFT JOIN (
		SELECT *, 
			ROW_NUMBER() OVER (PARTITION BY symbol_id ORDER BY created_at DESC) AS rn
		FROM symbol_parameter
		WHERE archived_at IS NULL
	) p ON s.id = p.symbol_id AND p.rn = 1
	WHERE scr.category_id = ?`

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
		if err := rows.Scan(&symbol.ID, &symbol.Symbol, &symbol.CategoryID, &symbol.Description, &symbol.ContractSize,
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
	updateQuery := `UPDATE symbol_category_relation SET contract_size = ?, digit = ?, min_lot = ?, max_lot = ?, lot_step = ?, trading_hours = ? WHERE symbol_id = ? AND category_id = ?`
	_, err = tx.Exec(updateQuery, symbol.ContractSize, symbol.Digit, symbol.MinLot, symbol.MaxLot, symbol.LotStep, symbol.TradingHours, symbol.ID, symbol.CategoryID)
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
