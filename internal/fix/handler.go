package fix

import (
	"centroid-pricing/internal/ws"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/quickfixgo/enum"
	"github.com/quickfixgo/field"
	"github.com/quickfixgo/fix44/marketdatarequest"
	"github.com/quickfixgo/quickfix"
	"github.com/quickfixgo/tag"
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

// HandleMarketData parses and broadcasts market data updates
func (a *PricingApplication) HandleMarketData(msg *quickfix.Message) {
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

	for i := 0; i < group.Len(); i++ {
		entry := group.Get(i)

		var entryType field.MDEntryTypeField
		var px field.MDEntryPxField
		var size field.MDEntrySizeField
		var entryTime field.MDEntryTimeField

		if err := entry.Get(&entryType); err != nil {
			log.Printf("[MarketData] Missing MDEntryType: %v", err)
			continue
		}
		if err := entry.Get(&px); err != nil {
			log.Printf("[MarketData] Missing MDEntryPx: %v", err)
			continue
		}
		if err := entry.Get(&size); err != nil {
			log.Printf("[MarketData] Missing MDEntrySize: %v", err)
			continue
		}
		if err := entry.Get(&entryTime); err != nil {
			log.Printf("[MarketData] Missing MDEntryTime: %v", err)
			continue
		}

		entryTypeStr := map[string]string{
			string(enum.MDEntryType_BID):   "Bid",
			string(enum.MDEntryType_OFFER): "Ask",
		}[string(entryType.Value())]
		if entryTypeStr == "" {
			entryTypeStr = string(entryType.Value())
		}

		tick := map[string]string{
			"symbol":    symbol,
			"type":      entryTypeStr,
			"price":     px.String(),
			"size":      size.String(),
			"entryTime": entryTime.String(),
		}

		data, err := json.Marshal(tick)
		if err != nil {
			log.Printf("[MarketData] JSON marshal error: %v", err)
			continue
		}

		if a.WSHub != nil {
			select {
			case a.WSHub.Broadcast <- ws.Message{
				RoomID: symbol,
				Data:   data,
			}:
				// sent OK
			case <-a.WSHub.Done:
				log.Println("[MarketData] Hub is shutting down, stopping broadcast")
				return
			default:
				// Channel full → drop oldest item
				select {
				case <-a.WSHub.Broadcast:
					// dropped oldest message
				default:
					// If somehow empty, continue silently
				}

				// Now insert newest message (always accepted)
				a.WSHub.Broadcast <- ws.Message{
					RoomID: symbol,
					Data:   data,
				}
			}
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

func debounce(symbol string, delay time.Duration, f func()) {
	mu.Lock()
	defer mu.Unlock()

	if timer, ok := debounceTimers[symbol]; ok {
		timer.Stop()
	}
	debounceTimers[symbol] = time.AfterFunc(delay, f)
}
