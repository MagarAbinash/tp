package dummy

import (
	"centroid-pricing/internal/models"
	"context"
	"log"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// MinuteBarGenerator generates minute bar data for symbols
type MinuteBarGenerator struct {
	bars     map[int]*models.MinuteBar // symbolID -> current minute bar
	barMu    sync.RWMutex
	done     chan struct{}
	interval time.Duration
}

// NewMinuteBarGenerator creates a new minute bar generator
func NewMinuteBarGenerator() *MinuteBarGenerator {
	return &MinuteBarGenerator{
		bars:     make(map[int]*models.MinuteBar),
		done:     make(chan struct{}),
		interval: time.Minute,
	}
}

// Start begins the minute bar aggregation process
func (m *MinuteBarGenerator) Start() {
	log.Println("[MinuteBarGenerator] Starting minute bar aggregation...")
	go m.runMinuteBarRoller()
}

// Stop stops the minute bar generator
func (m *MinuteBarGenerator) Stop() {
	log.Println("[MinuteBarGenerator] Stopping minute bar aggregation...")
	close(m.done)
}

// runMinuteBarRoller rolls over minute bars at the interval
func (m *MinuteBarGenerator) runMinuteBarRoller() {
	// Calculate time until next minute boundary
	now := time.Now()
	nextMinute := now.Truncate(time.Minute).Add(time.Minute)
	time.Sleep(time.Until(nextMinute))

	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	for {
		select {
		case <-m.done:
			log.Println("[MinuteBarGenerator] Minute bar roller stopped")
			return
		case <-ticker.C:
			m.rollBars()
		}
	}
}

// rollBars resets minute bars for the new minute
func (m *MinuteBarGenerator) rollBars() {
	m.barMu.Lock()
	defer m.barMu.Unlock()

	timestamp := time.Now().Truncate(time.Minute)
	for symbolID, bar := range m.bars {
		// Save the completed bar (in real implementation, this would go to DB)
		log.Printf("[MinuteBarGenerator] Completed bar for symbol %d: O=%s H=%s L=%s C=%s",
			symbolID, bar.OpenBid.String(), bar.HighBid.String(), bar.LowBid.String(), bar.CloseBid.String())

		// Reset for new minute - use previous close as new open
		bar.Timestamp = timestamp
		bar.OpenBid = bar.CloseBid
		bar.OpenAsk = bar.CloseAsk
		bar.HighBid = bar.CloseBid
		bar.HighAsk = bar.CloseAsk
		bar.LowBid = bar.CloseBid
		bar.LowAsk = bar.CloseAsk
		bar.TickCount = 0
		bar.Volume = decimal.Zero
		bar.LastUpdated = time.Now()
	}
}

// UpdateBar updates the current minute bar with a new tick
func (m *MinuteBarGenerator) UpdateBar(ctx context.Context, symbolID int, bid, ask decimal.Decimal) {
	m.barMu.Lock()
	defer m.barMu.Unlock()

	now := time.Now()
	timestamp := now.Truncate(time.Minute)

	bar, exists := m.bars[symbolID]
	if !exists {
		// Create new bar
		bar = &models.MinuteBar{
			SymbolID:    symbolID,
			Timestamp:   timestamp,
			OpenBid:     bid,
			HighBid:     bid,
			LowBid:      bid,
			CloseBid:    bid,
			OpenAsk:     ask,
			HighAsk:     ask,
			LowAsk:      ask,
			CloseAsk:    ask,
			TickCount:   0,
			Volume:      decimal.Zero,
			CreatedAt:   now,
			LastUpdated: now,
		}
		m.bars[symbolID] = bar
	}

	// Update OHLC
	if bid.GreaterThan(bar.HighBid) {
		bar.HighBid = bid
	}
	if bid.LessThan(bar.LowBid) {
		bar.LowBid = bid
	}
	if ask.GreaterThan(bar.HighAsk) {
		bar.HighAsk = ask
	}
	if ask.LessThan(bar.LowAsk) {
		bar.LowAsk = ask
	}

	bar.CloseBid = bid
	bar.CloseAsk = ask
	bar.TickCount++
	bar.LastUpdated = now
}

// GetBar returns the current minute bar for a symbol
func (m *MinuteBarGenerator) GetBar(ctx context.Context, symbolID int) *models.MinuteBar {
	m.barMu.RLock()
	defer m.barMu.RUnlock()

	if bar, exists := m.bars[symbolID]; exists {
		// Return a copy to avoid race conditions
		barCopy := *bar
		return &barCopy
	}
	return nil
}

// GetLastMinuteBar returns the last completed minute bar for a symbol
// This can be used as a drop-in implementation for the ws.GetLastMinuteBar function
func (m *MinuteBarGenerator) GetLastMinuteBar(ctx context.Context, symbolID int, timeframe string) (*models.MinuteBar, error) {
	return m.GetBar(ctx, symbolID), nil
}
