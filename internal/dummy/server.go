package dummy

import (
	"centroid-pricing/internal/cache"
	"centroid-pricing/internal/database"
	"centroid-pricing/internal/models"
	utils "centroid-pricing/internal/utility"
	"centroid-pricing/internal/ws"
	"context"
	"encoding/json"
	"log"
	"math/rand"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

const (
	// TickInterval is the interval between simulated ticks
	TickInterval = time.Second
	// PriceVariation is the maximum random price variation per tick (0.002%)
	PriceVariation = 0.00002
	// MaxTickChangePips is the maximum absolute price change per tick in pips (0.00001 units)
	// This prevents outlier jumps on any single tick
	MaxTickChangePips = 5
)

// DummyServer simulates market data and broadcasts to the websocket hub
type DummyServer struct {
	WSHub        *ws.Hub
	Cache        cache.Service
	DB           database.Service
	Publisher    cache.Publisher
	BarGenerator *MinuteBarGenerator
	done         chan struct{}
	symbols      map[int]*SymbolState    // ID -> State
	uniqueStates map[string]*SymbolState // Symbol Name -> State
	symbolMu     sync.RWMutex
}

// SymbolState tracks the current price state for a symbol
type SymbolState struct {
	ID            int
	Symbol        string
	Bid           decimal.Decimal
	Ask           decimal.Decimal
	Spread        decimal.Decimal
	High          decimal.Decimal
	Low           decimal.Decimal
	OpenBid       decimal.Decimal
	OpenAsk       decimal.Decimal
	CloseBid      decimal.Decimal
	CloseAsk      decimal.Decimal
	Volume        decimal.Decimal
	CurrentMinute time.Time // tracks the current minute for OHLC resets
}

// NewDummyServer creates a new dummy server instance
func NewDummyServer(hub *ws.Hub, cacheService cache.Service, dbService database.Service) *DummyServer {
	return &DummyServer{
		WSHub:        hub,
		Cache:        cacheService,
		DB:           dbService,
		Publisher:    cache.NewPublisher(),
		BarGenerator: NewMinuteBarGenerator(),
		done:         make(chan struct{}),
		symbols:      make(map[int]*SymbolState),
		uniqueStates: make(map[string]*SymbolState),
	}
}

// Start begins the dummy market data simulation
func (d *DummyServer) Start(ctx context.Context) {
	log.Println("[DummyServer] Starting market data simulation...")

	// Initialize symbols from cache
	d.initializeSymbols(ctx)

	// Start minute bar generator for chart data
	if d.BarGenerator != nil {
		d.BarGenerator.Start()
	}

	// Start the tick generator
	go d.runTickGenerator()
}

// Stop stops the dummy server
func (d *DummyServer) Stop() {
	log.Println("[DummyServer] Stopping market data simulation...")
	if d.BarGenerator != nil {
		d.BarGenerator.Stop()
	}
	close(d.done)
}

// initializeSymbols loads symbols from cache and initializes their price state
// It fetches the last 1m bar from DB to ensure price continuity with historical data
func (d *DummyServer) initializeSymbols(ctx context.Context) {
	symbols := d.Cache.GetAllSymbols(ctx)
	if symbols == nil {
		log.Println("[DummyServer] No symbols found in cache")
		return
	}

	d.symbolMu.Lock()
	defer d.symbolMu.Unlock()

	for _, sym := range symbols {
		if state, exists := d.uniqueStates[sym.Symbol]; exists {
			log.Printf("[DummyServer] Symbol %s (ID %d) sharing price state with existing instance", sym.Symbol, sym.ID)
			d.symbols[sym.ID] = state
			continue
		}

		// Try to get the last minute bar from DB to continue from historical price
		var basePrice decimal.Decimal
		if d.DB != nil {
			lastBar, err := d.DB.GetLastMinuteBar(ctx, sym.ID, "1m")
			if err == nil && lastBar != nil {
				// Use the close bid price as starting point for continuity
				basePrice = lastBar.CloseBid
				log.Printf("[DummyServer] Symbol %s starting from DB price: %s", sym.Symbol, basePrice.String())
			} else {
				// Fallback to generated base price if no historical data
				basePrice = generateBasePrice(sym.Symbol)
				log.Printf("[DummyServer] Symbol %s using generated price: %s (no DB history)", sym.Symbol, basePrice.String())
			}
		} else {
			// No DB available, use generated price
			basePrice = generateBasePrice(sym.Symbol)
		}

		spread := basePrice.Mul(decimal.NewFromFloat(0.0001)) // 0.01% spread

		newState := &SymbolState{
			ID:            sym.ID,
			Symbol:        sym.Symbol,
			Bid:           basePrice,
			Ask:           basePrice.Add(spread),
			Spread:        spread,
			High:          basePrice.Add(spread),
			Low:           basePrice,
			OpenBid:       basePrice,
			OpenAsk:       basePrice.Add(spread),
			CloseBid:      basePrice,
			CloseAsk:      basePrice.Add(spread),
			Volume:        decimal.Zero,
			CurrentMinute: time.Now().Truncate(time.Minute),
		}

		d.symbols[sym.ID] = newState
		d.uniqueStates[sym.Symbol] = newState
	}

	log.Printf("[DummyServer] Initialized %d symbols", len(d.symbols))
}

// runTickGenerator generates random price ticks at regular intervals
func (d *DummyServer) runTickGenerator() {
	ticker := time.NewTicker(TickInterval)
	defer ticker.Stop()

	for {
		select {
		case <-d.done:
			log.Println("[DummyServer] Tick generator stopped")
			return
		case <-ticker.C:
			d.generateAndBroadcastTicks()
		}
	}
}

// generateAndBroadcastTicks generates random price changes and broadcasts them
func (d *DummyServer) generateAndBroadcastTicks() {
	d.symbolMu.Lock()
	defer d.symbolMu.Unlock()

	ctx := context.Background()

	// 1. Generate ticks and broadcast once for each unique symbol name
	for _, state := range d.uniqueStates {
		// Generate random price movement
		d.updateSymbolPrice(state)

		// Create WS tick data (we can use ID 0 here or state.ID, WS only cares about Symbol name for room)
		tickData := d.createTickData(state.ID, state)

		// Broadcast to websocket
		d.broadcastTick(state.Symbol, tickData)

		// Publish tick data to Redis Pub/Sub channel (for trading service subscribers)
		if d.Publisher != nil {
			if err := d.Publisher.PublishTickData(ctx, state.Symbol, tickData); err != nil {
				log.Printf("[DummyServer] Failed to publish tick data for %s: %v", state.Symbol, err)
			}
		}
	}

	// 2. Update cache and minute bars for EVERY specific symbol ID
	for id, state := range d.symbols {
		tickData := d.createTickData(id, state)

		// Update minute bar generator for chart data
		if d.BarGenerator != nil {
			d.BarGenerator.UpdateBar(ctx, id, state.Bid, state.Ask)
		}

		// Cache the current price for dummy trading (uses same Redis keys as trading service)
		if d.Cache != nil {
			if err := d.Cache.SetCurrentPriceFromTick(ctx, &tickData); err != nil {
				log.Printf("[DummyServer] Failed to cache price for %s (ID %d): %v", state.Symbol, id, err)
			}
		}
	}
}

// updateSymbolPrice applies random price movement to a symbol
// It resets OHLC values at each new minute boundary so that candlestick bars
// don't accumulate a huge range, and clamps per-tick changes to avoid spikes.
func (d *DummyServer) updateSymbolPrice(state *SymbolState) {
	// Check if we've crossed into a new minute and reset OHLC
	nowMinute := time.Now().Truncate(time.Minute)
	if nowMinute.After(state.CurrentMinute) {
		state.CurrentMinute = nowMinute
		state.OpenBid = state.Bid
		state.OpenAsk = state.Ask
		state.High = state.Bid
		state.Low = state.Bid
		state.Volume = decimal.Zero
	}

	// Random walk: -1, 0, or +1 direction
	direction := rand.Intn(3) - 1
	variance := decimal.NewFromFloat(PriceVariation * float64(direction))
	change := state.Bid.Mul(variance)

	// Clamp to max tick change (MaxTickChangePips * 0.00001)
	maxChange := decimal.NewFromFloat(float64(MaxTickChangePips) * 0.00001)
	if change.Abs().GreaterThan(maxChange) {
		if change.IsNegative() {
			change = maxChange.Neg()
		} else {
			change = maxChange
		}
	}

	// Update bid price and round to 5 decimal places
	state.Bid = state.Bid.Add(change).Round(5)
	state.Ask = state.Bid.Add(state.Spread).Round(5)

	// Update high/low for current minute bar
	if state.Bid.GreaterThan(state.High) {
		state.High = state.Bid
	}
	if state.Bid.LessThan(state.Low) {
		state.Low = state.Bid
	}

	// Update close prices
	state.CloseBid = state.Bid
	state.CloseAsk = state.Ask

	// Increment volume
	state.Volume = state.Volume.Add(decimal.NewFromInt(int64(rand.Intn(100) + 1)))
}

// createTickData creates a TickDataEnriched object from the symbol state
func (d *DummyServer) createTickData(id int, state *SymbolState) models.TickDataEnriched {
	return models.TickDataEnriched{
		ID:        id,
		Symbol:    state.Symbol,
		Bid:       state.Bid,
		Ask:       state.Ask,
		Timestamp: time.Now(),
		Bar: models.Bar{
			Open:  state.OpenBid,
			High:  state.High,
			Low:   state.Low,
			Close: state.CloseBid,
		},
	}
}

// broadcastTick sends tick data to the websocket hub
func (d *DummyServer) broadcastTick(symbol string, tickData models.TickDataEnriched) {
	if symbol == "XAUUSD" {
		utils.LogInfo("[DummyServer] XAUUSD tick data: %v", tickData)
	}
	data, err := json.Marshal(tickData)
	if err != nil {
		log.Printf("[DummyServer] JSON marshal error for %s: %v", symbol, err)
		return
	}

	if d.WSHub != nil {
		select {
		case d.WSHub.Broadcast <- ws.Message{
			RoomID: symbol,
			Data:   data,
		}:
			// sent OK
		case <-d.WSHub.Done:
			log.Println("[DummyServer] Hub is shutting down, stopping broadcast")
			return
		default:
			// Channel full → drop oldest item
			select {
			case <-d.WSHub.Broadcast:
				// dropped oldest message
			default:
				// If somehow empty, continue silently
			}

			// Now insert newest message
			d.WSHub.Broadcast <- ws.Message{
				RoomID: symbol,
				Data:   data,
			}
		}
	}
}

// AddSymbol adds a new symbol to the dummy server for simulation
func (d *DummyServer) AddSymbol(id int, symbol string, basePrice decimal.Decimal) {
	d.symbolMu.Lock()
	defer d.symbolMu.Unlock()

	if state, exists := d.uniqueStates[symbol]; exists {
		log.Printf("[DummyServer] Added symbol %s (ID %d) sharing price state with existing instance", symbol, id)
		d.symbols[id] = state
		return
	}

	spread := basePrice.Mul(decimal.NewFromFloat(0.0001))
	newState := &SymbolState{
		ID:            id,
		Symbol:        symbol,
		Bid:           basePrice,
		Ask:           basePrice.Add(spread),
		Spread:        spread,
		High:          basePrice.Add(spread),
		Low:           basePrice,
		OpenBid:       basePrice,
		OpenAsk:       basePrice.Add(spread),
		CloseBid:      basePrice,
		CloseAsk:      basePrice.Add(spread),
		Volume:        decimal.Zero,
		CurrentMinute: time.Now().Truncate(time.Minute),
	}

	d.symbols[id] = newState
	d.uniqueStates[symbol] = newState

	log.Printf("[DummyServer] Added symbol %s with base price %s", symbol, basePrice.String())
}

// RemoveSymbol removes a symbol from simulation
func (d *DummyServer) RemoveSymbol(id int) {
	d.symbolMu.Lock()
	defer d.symbolMu.Unlock()

	if state, ok := d.symbols[id]; ok {
		log.Printf("[DummyServer] Removed symbol %s (ID %d)", state.Symbol, id)
		delete(d.symbols, id)

		// If no other IDs use this symbol name, we can clean up uniqueStates
		inUse := false
		for _, s := range d.symbols {
			if s.Symbol == state.Symbol {
				inUse = true
				break
			}
		}
		if !inUse {
			delete(d.uniqueStates, state.Symbol)
		}
	}
}

// GetSymbolState returns the current state of a symbol
func (d *DummyServer) GetSymbolState(id int) *SymbolState {
	d.symbolMu.RLock()
	defer d.symbolMu.RUnlock()

	if state, ok := d.symbols[id]; ok {
		return state
	}
	return nil
}

// generateBasePrice generates a reasonable base price for different symbol types
func generateBasePrice(symbol string) decimal.Decimal {
	// Generate different base prices based on symbol patterns
	switch {
	case len(symbol) >= 6 && (symbol[:3] == "EUR" || symbol[:3] == "GBP" || symbol[:3] == "AUD"):
		// Forex majors: typically around 1.0 - 2.0
		return decimal.NewFromFloat(1.0 + rand.Float64())
	case len(symbol) >= 6 && (symbol[:3] == "USD" && symbol[3:6] == "JPY"):
		// USDJPY: typically around 100-150
		return decimal.NewFromFloat(100.0 + rand.Float64()*50)
	case len(symbol) >= 3 && symbol[:3] == "XAU":
		// Gold: typically around 1800-2000
		return decimal.NewFromFloat(1800.0 + rand.Float64()*200)
	case len(symbol) >= 3 && symbol[:3] == "XAG":
		// Silver: typically around 20-30
		return decimal.NewFromFloat(20.0 + rand.Float64()*10)
	default:
		// Default: random price between 1 and 100
		return decimal.NewFromFloat(1.0 + rand.Float64()*99)
	}
}
