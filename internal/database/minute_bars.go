package database

import (
	"centroid-pricing/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/shopspring/decimal"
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
	// Parse the timeframe
	minutes, err := parseTimeframeToMinutes(tf)
	if err != nil {
		// Fallback to 1m if invalid
		minutes = 1
	}

	var bars models.MinuteBarResponse
	bars.SymbolID = symbolID
	bars.Limit = limit
	bars.TimeFrame = tf
	bars.EndTimeUsed = before

	if minutes <= 1 {
		const q = `
		SELECT timestamp, open_bid, high_bid, low_bid, close_bid, volume
		FROM minute_bars
		WHERE symbol_id = ?
		  AND timestamp <= ?
		ORDER BY timestamp DESC
		LIMIT ?
	`

		rows, err := s.db.Query(q, symbolID, before, limit)
		if err != nil {
			return nil, fmt.Errorf("failed to get minute bars: %w", err)
		}
		defer rows.Close()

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
	} else {
		// Aggregated logic for strict timeframes > 1m
		window := int64(minutes * 60)

		// Optimization: Efficient query using derived table for aggregation boundaries
		// We use DIV to bucket timestamps, then aggregate.
		// Note: We need OPEN from the earliest bar in the bucket and CLOSE from the latest.
		// We join back to the original table to get these specific values.

		fullQuery := `
			SELECT
				FROM_UNIXTIME(agg.bucket_val * ?) as ts_bucket,
				b_open.open_bid,
				agg.high,
				agg.low,
				b_close.close_bid,
				agg.vol
			FROM (
				SELECT
					(UNIX_TIMESTAMP(timestamp) DIV ?) as bucket_val,
					MIN(timestamp) as min_ts,
					MAX(timestamp) as max_ts,
					MAX(high_bid) as high,
					MIN(low_bid) as low,
					SUM(volume) as vol
				FROM minute_bars
				WHERE symbol_id = ? AND timestamp <= ?
				GROUP BY bucket_val
				ORDER BY bucket_val DESC
				LIMIT ?
			) agg
			JOIN minute_bars b_open ON b_open.symbol_id = ? AND b_open.timestamp = agg.min_ts
			JOIN minute_bars b_close ON b_close.symbol_id = ? AND b_close.timestamp = agg.max_ts
			ORDER BY ts_bucket DESC
		`

		rows, err := s.db.Query(fullQuery,
			window,           // For outer select timestamp conversion
			window,           // For inner group by
			symbolID, before, // Where clause
			limit,    // Limit
			symbolID, // Join Open
			symbolID, // Join Close
		)
		if err != nil {
			return nil, fmt.Errorf("failed to get aggregated bars: %w", err)
		}
		defer rows.Close()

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
				return nil, fmt.Errorf("failed to scan aggregated row: %w", err)
			}
			bars.Bars = append(bars.Bars, bar)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	length := len(bars.Bars)
	if length == 0 {
		return nil, nil
	}

	bars.LastBarTime = bars.Bars[0].Timestamp

	return &bars, nil
}

func (s *service) GetLastMinuteBar(ctx context.Context, symbolID int, timeframe string) (*models.MinuteBar, error) {
	// Parse the timeframe to determine how many minutes of data to aggregate
	minuteCount, err := parseTimeframeToMinutes(timeframe)
	if err != nil {
		return nil, fmt.Errorf("invalid timeframe: %w", err)
	}

	// For 1-minute bars, fetch a single bar
	if minuteCount == 1 {
		return s.getLastSingleMinuteBar(ctx, symbolID)
	}

	// For larger timeframes, fetch multiple bars and aggregate them
	return s.getAggregatedBar(ctx, symbolID, minuteCount)
}

// parseTimeframeToMinutes parses timeframe strings like "1m", "5m", "1h", "1d", "1w", "1M", "1y"
// and returns the equivalent number of minutes
func parseTimeframeToMinutes(timeframe string) (int, error) {
	if len(timeframe) < 2 {
		return 0, fmt.Errorf("timeframe too short: %s", timeframe)
	}

	// Extract the numeric part (all characters except the last one)
	numStr := timeframe[:len(timeframe)-1]
	unit := timeframe[len(timeframe)-1]

	// Parse the number
	var count int
	_, err := fmt.Sscanf(numStr, "%d", &count)
	if err != nil || count <= 0 {
		return 0, fmt.Errorf("invalid timeframe number: %s", numStr)
	}

	// Convert to minutes based on unit
	switch unit {
	case 'm': // Minute
		return count, nil
	case 'h': // Hour
		return count * 60, nil
	case 'd': // Day
		return count * 60 * 24, nil
	case 'w': // Week
		return count * 60 * 24 * 7, nil
	case 'M': // Month (assuming 30 days)
		return count * 60 * 24 * 30, nil
	case 'y': // Year (assuming 365 days)
		return count * 60 * 24 * 365, nil
	default:
		return 0, fmt.Errorf("unknown timeframe unit: %c", unit)
	}
}

// getLastSingleMinuteBar fetches the most recent single minute bar
func (s *service) getLastSingleMinuteBar(ctx context.Context, symbolID int) (*models.MinuteBar, error) {
	const q = `
		SELECT symbol_id, timestamp, open_bid, high_bid, low_bid, close_bid,
			   open_ask, high_ask, low_ask, close_ask, tick_count, volume,
			   last_updated, created_at
		FROM minute_bars
		WHERE symbol_id = ? AND timestamp <= ?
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

// getAggregatedBar fetches multiple minute bars and aggregates them into a single bar
func (s *service) getAggregatedBar(ctx context.Context, symbolID int, minuteCount int) (*models.MinuteBar, error) {
	const q = `
		SELECT symbol_id, timestamp, open_bid, high_bid, low_bid, close_bid,
			   open_ask, high_ask, low_ask, close_ask, tick_count, volume,
			   last_updated, created_at
		FROM minute_bars
		WHERE symbol_id = ? AND timestamp <= ?
		ORDER BY timestamp DESC
		LIMIT ?
	`

	timestamp := time.Now()
	rows, err := s.db.QueryContext(ctx, q, symbolID, timestamp, minuteCount)
	if err != nil {
		return nil, fmt.Errorf("failed to query minute bars: %w", err)
	}
	defer rows.Close()

	var bars []models.MinuteBar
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
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		bars = append(bars, bar)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(bars) == 0 {
		return nil, nil
	}

	// Aggregate bars: open from oldest, close from newest, high/low from extremes
	// Note: bars are ordered DESC, so bars[0] is newest, bars[len-1] is oldest
	aggregated := models.MinuteBar{
		SymbolID:    bars[0].SymbolID,
		Timestamp:   bars[len(bars)-1].Timestamp, // Use oldest timestamp as the bar's timestamp
		OpenBid:     bars[len(bars)-1].OpenBid,   // Open from oldest bar
		HighBid:     bars[0].HighBid,
		LowBid:      bars[0].LowBid,
		CloseBid:    bars[0].CloseBid, // Close from newest bar
		OpenAsk:     bars[len(bars)-1].OpenAsk,
		HighAsk:     bars[0].HighAsk,
		LowAsk:      bars[0].LowAsk,
		CloseAsk:    bars[0].CloseAsk,
		TickCount:   0,
		Volume:      decimal.Zero,
		LastUpdated: bars[0].LastUpdated,
		CreatedAt:   bars[len(bars)-1].CreatedAt,
	}

	// Find the actual high/low across all bars and sum tick count and volume
	for _, bar := range bars {
		if bar.HighBid.GreaterThan(aggregated.HighBid) {
			aggregated.HighBid = bar.HighBid
		}
		if bar.LowBid.LessThan(aggregated.LowBid) {
			aggregated.LowBid = bar.LowBid
		}
		if bar.HighAsk.GreaterThan(aggregated.HighAsk) {
			aggregated.HighAsk = bar.HighAsk
		}
		if bar.LowAsk.LessThan(aggregated.LowAsk) {
			aggregated.LowAsk = bar.LowAsk
		}
		aggregated.TickCount += bar.TickCount
		aggregated.Volume = aggregated.Volume.Add(bar.Volume)
	}

	return &aggregated, nil
}

// DeleteOldMinuteBars removes data older than the specified timestamp
func (s *service) DeleteOldMinuteBars(ctx context.Context, olderThan time.Time) error {
	const q = `DELETE FROM minute_bars WHERE timestamp < ?`

	res, err := s.db.ExecContext(ctx, q, olderThan)
	if err != nil {
		return fmt.Errorf("failed to delete old minute bars: %w", err)
	}

	rows, _ := res.RowsAffected()
	log.Printf("[Database] Deleted %d minute bars older than %v", rows, olderThan)

	return nil
}
