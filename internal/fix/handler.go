package fix

import (
	"centroid-pricing/internal/ws"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/quickfixgo/enum"
	"github.com/quickfixgo/field"
	"github.com/quickfixgo/fix44/marketdatarequest"
	"github.com/quickfixgo/quickfix"
	"github.com/quickfixgo/tag"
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
		log.Println("missing symbol tag:", err)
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
		log.Printf("❌ failed to get MDEntries group: %v\nRaw message: %s", err, msg.String())
		return
	}

	for i := 0; i < group.Len(); i++ {
		entry := group.Get(i)

		var entryType field.MDEntryTypeField
		var px field.MDEntryPxField
		var size field.MDEntrySizeField
		var entryTime field.MDEntryTimeField

		if err := entry.Get(&entryType); err != nil {
			log.Println("missing MDEntryType:", err)
			continue
		}
		if err := entry.Get(&px); err != nil {
			log.Println("missing MDEntryPx:", err)
			continue
		}
		if err := entry.Get(&size); err != nil {
			log.Println("missing MDEntrySize:", err)
			continue
		}
		if err := entry.Get(&entryTime); err != nil {
			log.Println("missing MDEntryTime:", err)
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
			log.Printf("❌ JSON marshal error: %v", err)
			continue
		}

		fmt.Println(string(data))

		a.WSHub.Broadcast <- ws.Message{
			RoomID: symbol,
			Data:   data,
		}
	}
}

// SubscribeToMarketData ensures only one request per symbol is sent
func (a *PricingApplication) SubscribeToMarketData(symbol string) {
	subMu.Lock()
	if subscribedSymbols[symbol] {
		subMu.Unlock()
		log.Printf("Already subscribed to %s", symbol)
		return
	}
	subMu.Unlock()

	debounce(symbol, time.Second, func() {
		subMu.Lock()
		defer subMu.Unlock()

		if subscribedSymbols[symbol] {
			return
		}
		subscribedSymbols[symbol] = true
	})
}

func (a *PricingApplication) UnsubscribeFromMarketData(symbol string) {
	if a.WSHub != nil && a.WSHub.HasSubscribers(symbol) {
		log.Printf("⚠️ Still subscribers for %s, not unsubscribing", symbol)
		return
	}

	subMu.Lock()
	defer subMu.Unlock()

	if !subscribedSymbols[symbol] {
		return
	}

	delete(subscribedSymbols, symbol)
	a.sendMarketDataUnsubscribe(symbol)
	log.Printf("✅ Unsubscribed from %s", symbol)
}

// sendMarketDataRequest constructs and sends a FIX MarketDataRequest
func (a *PricingApplication) sendMarketDataRequest(symbol string) {
	mdReqID := "SUB-" + symbol + "-" + time.Now().Format("150405")

	msg := marketdatarequest.New(
		field.NewMDReqID(mdReqID),
		field.NewSubscriptionRequestType(enum.SubscriptionRequestType_SNAPSHOT_PLUS_UPDATES),
		field.NewMarketDepth(1),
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

	if err := quickfix.SendToTarget(msg, a.sessionID); err != nil {
		log.Printf("Error sending market data request for %s: %v", symbol, err)
	}
}

func (a *PricingApplication) sendMarketDataUnsubscribe(symbol string) {
	mdReqID := "UNSUB-" + symbol + "-" + time.Now().Format("150405")

	msg := marketdatarequest.New(
		field.NewMDReqID(mdReqID),
		field.NewSubscriptionRequestType(enum.SubscriptionRequestType_DISABLE_PREVIOUS_SNAPSHOT_PLUS_UPDATE_REQUEST),
		field.NewMarketDepth(1),
	)

	symbolGroup := marketdatarequest.NewNoRelatedSymRepeatingGroup()
	sym := symbolGroup.Add()
	sym.Set(field.NewSymbol(symbol))
	msg.SetGroup(symbolGroup)

	if err := quickfix.SendToTarget(msg, a.sessionID); err != nil {
		log.Printf("Error sending unsubscribe for %s: %v", symbol, err)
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
