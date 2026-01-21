package database

import (
	"centroid-pricing/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

func (s *service) CreateMinuteBars(ctx context.Context, bar models.MinuteBar) (*models.MinuteBar, error) {
	const q = `
		INSERT INTO minute_bars (
			symbol_id, timestamp, open_bid, high_bid, low_bid, close_bid,
			open_ask, high_ask, low_ask, close_ask, tick_count, volume, last_updated
		) VALUES (
			?, ?, ?, ?, ?, ?,
			?, ?, ?, ?, ?, ?, ?
		)
		ON DUPLICATE KEY UPDATE
			high_bid = GREATEST(high_bid, VALUES(high_bid)),
			low_bid = LEAST(low_bid, VALUES(low_bid)),
			close_bid = VALUES(close_bid),
			high_ask = GREATEST(high_ask, VALUES(high_ask)),
			low_ask = LEAST(low_ask, VALUES(low_ask)),
			close_ask = VALUES(close_ask),
			tick_count = tick_count + VALUES(tick_count),
			volume = volume + VALUES(volume),
			last_updated = VALUES(last_updated)
	`

	_, err := s.db.ExecContext(ctx, q,
		bar.SymbolID, bar.Timestamp, bar.OpenBid, bar.HighBid, bar.LowBid, bar.CloseBid, bar.OpenAsk,
		bar.HighAsk, bar.LowAsk, bar.CloseAsk, bar.TickCount, bar.Volume, bar.LastUpdated,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to save minute bar: %w", err)
	}

	// Return the input bar (MySQL doesn't support RETURNING)
	return &bar, nil
}

// GetMinuteBar retrieves a specific bar
func (s *service) GetMinuteBar(ctx context.Context, symbolID int, timestamp time.Time) (*models.MinuteBar, error) {
	const q = `
		SELECT symbol_id, timestamp, open_bid, high_bid, low_bid, close_bid,
		       open_ask, high_ask, low_ask, close_ask, tick_count, volume,
		       last_updated, created_at
		FROM minute_bars
		WHERE symbol_id = ? AND timestamp = ?
	`

	var bar models.MinuteBar
	err := s.db.QueryRowContext(ctx, q, symbolID, timestamp).Scan(
		&bar.SymbolID,
		&bar.Timestamp,
		&bar.OpenBid,
		&bar.HighBid,
		&bar.LowBid,
		&bar.CloseBid,
		&bar.OpenAsk,
		&bar.HighAsk,
		&bar.LowAsk,
		&bar.CloseAsk,
		&bar.TickCount,
		&bar.Volume,
		&bar.LastUpdated,
		&bar.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get minute bar: %w", err)
	}
	return &bar, nil
}

// GetMinuteBars retrieves bars within a time range
func (s *service) GetMinuteBars(ctx context.Context, symbolID int, start, end time.Time) ([]*models.MinuteBar, error) {
	const q = `
		SELECT symbol_id, timestamp, open_bid, high_bid, low_bid, close_bid,
		       open_ask, high_ask, low_ask, close_ask, tick_count, volume,
		       last_updated, created_at
		FROM minute_bars
		WHERE symbol_id = ? AND timestamp BETWEEN ? AND ?
		ORDER BY timestamp ASC
	`

	rows, err := s.db.QueryContext(ctx, q, symbolID, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to query minute bars: %w", err)
	}
	defer rows.Close()

	var bars []*models.MinuteBar
	for rows.Next() {
		var bar models.MinuteBar
		if err := rows.Scan(
			&bar.SymbolID,
			&bar.Timestamp,
			&bar.OpenBid,
			&bar.HighBid,
			&bar.LowBid,
			&bar.CloseBid,
			&bar.OpenAsk,
			&bar.HighAsk,
			&bar.LowAsk,
			&bar.CloseAsk,
			&bar.TickCount,
			&bar.Volume,
			&bar.LastUpdated,
			&bar.CreatedAt,
		); err != nil {
			return nil, err
		}
		bars = append(bars, &bar)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return bars, nil
}

// GetLatestMinuteBars retrieves the latest N bars per symbol
func (s *service) GetLatestMinuteBars(symbolID int, before time.Time, limit int, tf string) (*models.MinuteBarResponse, error) {
	const q = `
		SELECT timestamp, open_bid, high_bid, low_bid, close_bid, volume
		FROM minute_bars
		WHERE symbol_id = ?
		  AND timestamp < ?
		ORDER BY timestamp DESC
		LIMIT ?
	`

	rows, err := s.db.Query(q, symbolID, before, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get minute bars: %w", err)
	}
	defer rows.Close()

	var bars models.MinuteBarResponse
	for rows.Next() {
		var bar models.ResponseBar
		if err := rows.Scan(
			&bar.Timestamp,
			&bar.Open,
			&bar.High,
			&bar.Low,
			&bar.Close,
			&bar.Volume,
		); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		bars.Bars = append(bars.Bars, bar)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	length := len(bars.Bars)
	if length == 0 {
		return nil, nil
	}

	bars.SymbolID = symbolID
	bars.Limit = limit
	bars.LastBarTime = bars.Bars[length-1].Timestamp
	bars.EndTimeUsed = before
	bars.TimeFrame = tf

	return &bars, nil
}

func (s *service) GetLastMinuteBar(ctx context.Context, symbolID int) (*models.MinuteBar, error) {
	const q = `
		SELECT symbol_id, timestamp, open_bid, high_bid, low_bid, close_bid,
			   open_ask, high_ask, low_ask, close_ask, tick_count, volume,
			   last_updated, created_at
		FROM minute_bars
		WHERE symbol_id = ? AND timestamp < ?
		ORDER BY timestamp DESC
		LIMIT 1
	`

	timestamp := time.Now()
	var bar models.MinuteBar
	err := s.db.QueryRowContext(ctx, q, symbolID, timestamp).Scan(
		&bar.SymbolID,
		&bar.Timestamp,
		&bar.OpenBid,
		&bar.HighBid,
		&bar.LowBid,
		&bar.CloseBid,
		&bar.OpenAsk,
		&bar.HighAsk,
		&bar.LowAsk,
		&bar.CloseAsk,
		&bar.TickCount,
		&bar.Volume,
		&bar.LastUpdated,
		&bar.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get minute bar: %w", err)
	}
	return &bar, nil
}
