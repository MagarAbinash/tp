package fix

import (
	"centroid-pricing/internal/models"
	"centroid-pricing/internal/worker"
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/quickfixgo/enum"
	"github.com/quickfixgo/field"
	"github.com/quickfixgo/fix44/marketdataincrementalrefresh"
	"github.com/quickfixgo/fix44/marketdatarequest"
	"github.com/quickfixgo/fix44/marketdatasnapshotfullrefresh"
	"github.com/quickfixgo/quickfix"
	"github.com/quickfixgo/tag"
	"github.com/shopspring/decimal"
)

const (
	DebounceDelay = 1 * time.Second
	MarketDepth   = 1
)

var (
	mu                sync.Mutex
	subMu             sync.Mutex
	subscribedSymbols = make(map[string]bool)
	debounceTimers    = make(map[string]*time.Timer)
)

// ClearSubscribedSymbols clears all tracked subscriptions.
// This should be called on session logout so that symbols get re-subscribed on reconnect.
func ClearSubscribedSymbols() {
	subMu.Lock()
	defer subMu.Unlock()
	subscribedSymbols = make(map[string]bool)
	log.Println("[Subscribe] Cleared all subscription tracking")
}

// HandleMarketDataOneZero parses and broadcasts market data updates using TickDataEnriched model
func (a *PricingApplication) HandleMarketDataOneZero(msg *quickfix.Message) {
	snap := marketdatasnapshotfullrefresh.FromMessage(msg)

	symbol, err := snap.GetSymbol()
	if err != nil {
		log.Printf("[MarketData] Missing symbol tag: %v", err)
		return
	}

	noMDEntries, err := snap.GetNoMDEntries()
	if err != nil {
		log.Printf("[MarketData] Failed to get NoMDEntries: %v\nRaw message: %s", err, msg.String())
		return
	}

	// Initialize TickDataEnriched with zero values
	tickData := models.TickDataEnriched{
		Timestamp: time.Now(),
	}

	// Get symbol ID from cache if available
	if a.Cache != nil {
		sym := a.Cache.GetSymbolByName(context.Background(), symbol)
		if sym == nil {
			log.Printf("[MarketData] Skipping unknown symbol: %s", symbol)
			return
		}
		tickData.ID = sym.ID
	}
	tickData.Symbol = symbol

	// Collect bid and ask from entries
	for i := 0; i < noMDEntries.Len(); i++ {
		entry := noMDEntries.Get(i)

		entryType, err := entry.GetMDEntryType()
		if err != nil {
			log.Printf("[MarketData] Missing MDEntryType: %v", err)
			continue
		}

		px, err := entry.GetMDEntryPx()
		if err != nil {
			log.Printf("[MarketData] Missing MDEntryPx: %v", err)
			continue
		}

		switch entryType {
		case enum.MDEntryType_BID:
			tickData.Bid = px
		case enum.MDEntryType_OFFER:
			tickData.Ask = px
		}
	}

	// Calculate spread (Ask - Bid)
	// if !tickData.Ask.IsZero() && !tickData.Bid.IsZero() {
	// 	tickData.Spread = tickData.Ask.Sub(tickData.Bid)
	// }

	// Note: High and Low would need historical tracking which is outside the scope of this handler
	// They remain zero unless populated from elsewhere

	// Only proceed if we have BOTH bid and ask — skip partial/dirty ticks
	if tickData.Bid.IsZero() || tickData.Ask.IsZero() {
		log.Printf("[MarketData] Skipping publish for %s: incomplete tick (bid=%s, ask=%s)", symbol, tickData.Bid, tickData.Ask)
		return
	}

	if a.WSHub != nil {
		a.WSHub.BroadcastTick(&tickData)
	}

	// Publish tick data to Redis Pub/Sub channel
	if a.Publisher != nil {
		if err := a.Publisher.PublishTickData(context.Background(), symbol, tickData); err != nil {
			log.Printf("[MarketData] Failed to publish tick data: %v", err)
		}
	}

	// Submit tick data to worker pool for minute bar aggregation (if enabled)
	if a.TickWorker != nil {
		a.TickWorker.Submit(worker.TickDataJob(tickData))
	}
}

// HandleMarketDataCentroid parses and broadcasts market data updates using TickDataEnriched model
func (a *PricingApplication) HandleMarketDataCentroid(msg *quickfix.Message) {
	var symbolField field.SymbolField
	if err := msg.Body.Get(&symbolField); err != nil {
		log.Printf("[MarketData] Missing symbol tag: %v", err)
		return
	}
	symbol := symbolField.String()

	group := quickfix.NewRepeatingGroup(tag.NoMDEntries,
		quickfix.GroupTemplate{
			quickfix.GroupElement(tag.MDEntryType),
			quickfix.GroupElement(tag.MDEntryPx),
			quickfix.GroupElement(tag.MDEntrySize),
			quickfix.GroupElement(tag.MDEntryTime),
		},
	)

	if err := msg.Body.GetGroup(group); err != nil {
		log.Printf("[MarketData] Failed to get MDEntries group: %v\nRaw message: %s", err, msg.String())
		return
	}

	// Initialize TickDataEnriched with zero values
	tickData := models.TickDataEnriched{
		Timestamp: time.Now(),
	}

	// Get symbol ID from cache if available
	if a.Cache != nil {
		sym := a.Cache.GetSymbolByName(context.Background(), symbol)
		if sym == nil {
			log.Printf("[MarketData] Skipping unknown symbol: %s", symbol)
			return
		}
		tickData.ID = sym.ID
	}
	tickData.Symbol = symbol

	// Collect bid and ask from entries
	for i := 0; i < group.Len(); i++ {
		entry := group.Get(i)

		var entryType field.MDEntryTypeField
		var px field.MDEntryPxField

		if err := entry.Get(&entryType); err != nil {
			log.Printf("[MarketData] Missing MDEntryType: %v", err)
			continue
		}
		if err := entry.Get(&px); err != nil {
			log.Printf("[MarketData] Missing MDEntryPx: %v", err)
			continue
		}

		price, err := decimal.NewFromString(px.String())
		if err != nil {
			log.Printf("[MarketData] Failed to parse price: %v", err)
			continue
		}

		switch entryType.Value() {
		case enum.MDEntryType_BID:
			tickData.Bid = price
		case enum.MDEntryType_OFFER:
			tickData.Ask = price
		}
	}

	// Only proceed if we have BOTH bid and ask — skip partial/dirty ticks
	if tickData.Bid.IsZero() || tickData.Ask.IsZero() {
		log.Printf("[MarketData] Skipping publish for %s: incomplete tick (bid=%s, ask=%s)", symbol, tickData.Bid, tickData.Ask)
		return
	}

	if a.WSHub != nil {
		a.WSHub.BroadcastTick(&tickData)
	}

	// Publish tick data to Redis Pub/Sub channel
	if a.Publisher != nil {
		if err := a.Publisher.PublishTickData(context.Background(), symbol, tickData); err != nil {
			log.Printf("[MarketData] Failed to publish tick data: %v", err)
		}
	}

	// Submit tick data to worker pool for minute bar aggregation (if enabled)
	if a.TickWorker != nil {
		a.TickWorker.Submit(worker.TickDataJob(tickData))
	}
}

func (a *PricingApplication) onMarketDataIncrementalRefresh(msg *quickfix.Message) {
	refresh := marketdataincrementalrefresh.FromMessage(msg)
	noMDEntries, err := refresh.GetNoMDEntries()
	if err != nil {
		log.Printf("[MarketData] Failed to get NoMDEntries: %v", err)
		return
	}

	// Use a map to track which symbols actually got updated in this packet
	updatedSymbols := make(map[string]*models.TickDataEnriched)

	for i := 0; i < noMDEntries.Len(); i++ {
		group := noMDEntries.Get(i)

		// 1. Identify the Symbol and optional suffix from MDEntryID
		// Try Tag 55 first; fall back to deriving from MDEntryID (Tag 278)
		var entryIDSuffix string // suffix after symbol in MDEntryID (e.g. "00", "10")
		symbol, err := group.GetSymbol()
		if err != nil {
			// Fallback: derive symbol from MDEntryID (e.g. "XAUUSD00" → "XAUUSD")
			entryID, entryErr := group.GetMDEntryID()
			if entryErr != nil {
				log.Printf("[MarketData] Failed to get symbol or MDEntryID: symbol=%v, entryID=%v", err, entryErr)
				continue
			}
			// Match MDEntryID against known subscribed symbols
			symbol = resolveSymbolFromEntryID(entryID)
			if symbol == "" {
				log.Printf("[MarketData] Could not resolve symbol from MDEntryID: %s", entryID)
				continue
			}
			entryIDSuffix = entryID[len(symbol):]
		}

		// 2. Check the Action (Tag 279)
		// 0 = New, 1 = Change, 2 = Delete
		action, _ := group.GetMDUpdateAction()
		if action == enum.MDUpdateAction_DELETE {
			log.Printf("[MarketData] Skipping delete for symbol: %s", symbol)
			continue // Skip deletes for basic price streaming
		}

		// 3. Get or Create the Tick object for this symbol
		tick, exists := updatedSymbols[symbol]
		if !exists {
			tick = &models.TickDataEnriched{
				Symbol:    symbol,
				Timestamp: time.Now(),
			}
			// Fetch metadata from cache
			if a.Cache != nil {
				sym := a.Cache.GetSymbolByName(context.Background(), symbol)
				if sym == nil {
					log.Printf("[MarketData] Skipping unknown symbol in incremental refresh: %s", symbol)
					delete(updatedSymbols, symbol)
					continue
				}
				tick.ID = sym.ID
			}
			updatedSymbols[symbol] = tick
		}

		// 4. Extract Price and Type
		px, _ := group.GetMDEntryPx()

		// Try Tag 269 (MDEntryType) first; if missing, derive from MDEntryID suffix
		// Suffix convention: first char '0' = Bid, '1' = Offer (e.g. XAUUSD00 → Bid, XAUUSD10 → Offer)
		entryType, entryTypeErr := group.GetMDEntryType()
		if entryTypeErr != nil && len(entryIDSuffix) > 0 {
			switch entryIDSuffix[0] {
			case '0':
				entryType = enum.MDEntryType_BID
			case '1':
				entryType = enum.MDEntryType_OFFER
			}
		}

		switch entryType {
		case enum.MDEntryType_BID:
			tick.Bid = px
		case enum.MDEntryType_OFFER:
			tick.Ask = px
		}
	}

	// 5. Final Broadcast
	for symbol, tickData := range updatedSymbols {
		// Only publish if we have BOTH bid and ask — skip partial/dirty ticks
		if tickData.Bid.IsZero() || tickData.Ask.IsZero() {
			continue
		}

		if a.WSHub != nil {
			a.WSHub.BroadcastTick(tickData)
		}

		if a.Publisher != nil {
			a.Publisher.PublishTickData(context.Background(), symbol, *tickData)
		}

		// Submit tick data to worker pool (if enabled)
		if a.TickWorker != nil {
			a.TickWorker.Submit(worker.TickDataJob(*tickData))
		}
	}
}

// SubscribeToMarketData ensures only one request per symbol is sent
func (a *PricingApplication) SubscribeToMarketData(symbol string) {
	debounce(symbol, DebounceDelay, func() {
		subMu.Lock()
		defer subMu.Unlock()

		if subscribedSymbols[symbol] {
			log.Printf("[Subscribe] Already subscribed to %s", symbol)
			return
		}

		if a.Cache != nil {
			if sym := a.Cache.GetSymbolByName(context.Background(), symbol); sym == nil {
				log.Printf("[Subscribe] Cannot subscribe to %s: symbol not found in database/cache", symbol)
				return
			}
		}

		subscribedSymbols[symbol] = true
		a.sendMarketDataRequest(symbol)
		log.Printf("[Subscribe] Subscribed to market data for %s", symbol)
	})
}

func (a *PricingApplication) UnsubscribeFromMarketData(symbol string) {
	if a.WSHub != nil && a.WSHub.HasSubscribers(symbol) {
		log.Printf("[Unsubscribe] Still subscribers for %s, not unsubscribing", symbol)
		return
	}

	subMu.Lock()
	defer subMu.Unlock()

	if !subscribedSymbols[symbol] {
		log.Printf("[Unsubscribe] Not subscribed to %s", symbol)
		return
	}

	delete(subscribedSymbols, symbol)
	a.sendMarketDataUnsubscribe(symbol)
	log.Printf("[Unsubscribe] Unsubscribed from %s", symbol)
}

// sendMarketDataRequest constructs and sends a FIX MarketDataRequest
func (a *PricingApplication) sendMarketDataRequest(symbol string) {
	a.mu.RLock()
	if !a.loggedOn {
		a.mu.RUnlock()
		log.Printf("[MarketData] Cannot subscribe to %s: not logged on", symbol)
		return
	}
	sessionID := a.sessionID
	a.mu.RUnlock()

	mdReqID := "SUB-" + symbol + "-" + time.Now().Format("150405")

	msg := marketdatarequest.New(
		field.NewMDReqID(mdReqID),
		field.NewSubscriptionRequestType(enum.SubscriptionRequestType_SNAPSHOT_PLUS_UPDATES),
		field.NewMarketDepth(MarketDepth),
	)
	msg.Set(field.NewMDUpdateType(enum.MDUpdateType_FULL_REFRESH))

	entryTypeGroup := marketdatarequest.NewNoMDEntryTypesRepeatingGroup()
	bid := entryTypeGroup.Add()
	bid.Set(field.NewMDEntryType(enum.MDEntryType_BID))
	ask := entryTypeGroup.Add()
	ask.Set(field.NewMDEntryType(enum.MDEntryType_OFFER))
	msg.SetGroup(entryTypeGroup)

	symbolGroup := marketdatarequest.NewNoRelatedSymRepeatingGroup()
	sym := symbolGroup.Add()
	sym.Set(field.NewSymbol(symbol))
	msg.SetGroup(symbolGroup)

	if err := quickfix.SendToTarget(msg, sessionID); err != nil {
		log.Printf("[MarketData] Error sending subscription request for %s: %v", symbol, err)
		// Remove from subscribed list if send fails
		subMu.Lock()
		delete(subscribedSymbols, symbol)
		subMu.Unlock()
	} else {
		log.Printf("[MarketData] Subscription request sent for %s", symbol)
	}
}

func (a *PricingApplication) sendMarketDataUnsubscribe(symbol string) {
	a.mu.RLock()
	if !a.loggedOn {
		a.mu.RUnlock()
		log.Printf("[MarketData] Cannot unsubscribe from %s: not logged on", symbol)
		return
	}
	sessionID := a.sessionID
	a.mu.RUnlock()

	mdReqID := "UNSUB-" + symbol + "-" + time.Now().Format("150405")

	msg := marketdatarequest.New(
		field.NewMDReqID(mdReqID),
		field.NewSubscriptionRequestType(enum.SubscriptionRequestType_DISABLE_PREVIOUS_SNAPSHOT_PLUS_UPDATE_REQUEST),
		field.NewMarketDepth(MarketDepth),
	)

	symbolGroup := marketdatarequest.NewNoRelatedSymRepeatingGroup()
	sym := symbolGroup.Add()
	sym.Set(field.NewSymbol(symbol))
	msg.SetGroup(symbolGroup)

	if err := quickfix.SendToTarget(msg, sessionID); err != nil {
		log.Printf("[MarketData] Error sending unsubscribe request for %s: %v", symbol, err)
	} else {
		log.Printf("[MarketData] Unsubscribe request sent for %s", symbol)
	}
}

// resolveSymbolFromEntryID tries to match an MDEntryID (e.g. "XAUUSD00")
// against the subscribedSymbols map to find which symbol it belongs to.
// Returns the longest matching symbol, or "" if no match is found.
func resolveSymbolFromEntryID(entryID string) string {
	subMu.Lock()
	defer subMu.Unlock()

	var best string
	for sym := range subscribedSymbols {
		if strings.HasPrefix(entryID, sym) && len(sym) > len(best) {
			best = sym
		}
	}
	return best
}

func debounce(symbol string, delay time.Duration, f func()) {
	mu.Lock()
	defer mu.Unlock()

	if timer, ok := debounceTimers[symbol]; ok {
		timer.Stop()
	}
	debounceTimers[symbol] = time.AfterFunc(delay, f)
}
