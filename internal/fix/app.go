package fix

import (
	"centroid-pricing/internal/cache"
	db "centroid-pricing/internal/database"
	"centroid-pricing/internal/worker"
	"centroid-pricing/internal/ws"
	"context"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/quickfixgo/enum"
	"github.com/quickfixgo/field"
	"github.com/quickfixgo/quickfix"
)

type PricingApplication struct {
	mu         sync.RWMutex
	sessionID  quickfix.SessionID
	loggedOn   bool
	settings   *quickfix.Settings
	username   string
	password   string
	Initiator  *quickfix.Initiator
	WSHub      *ws.Hub
	Cache      cache.Service
	TickWorker *worker.TickDataWorkerPool
	Publisher  cache.Publisher
	DB         *db.Service
}

func NewFixApp() *PricingApplication {
	return &PricingApplication{}
}

// IsLoggedOn returns true if the FIX session is logged on
func (a *PricingApplication) IsLoggedOn() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.loggedOn
}

func (a *PricingApplication) OnCreate(sessionID quickfix.SessionID) {
	log.Printf("[Lifecycle] Session created: %s", sessionID)
}

func (a *PricingApplication) OnLogon(sessionID quickfix.SessionID) {
	log.Printf("[Lifecycle] Session logged on: %s", sessionID)

	a.mu.Lock()
	a.loggedOn = true
	a.sessionID = sessionID
	a.mu.Unlock()

	// Subscribe to all symbols from cache on every logon (initial or reconnect)
	go a.SubscribeAllSymbols()

	// if os.Getenv("APP_ENV") == "local" {
	// 	log.Println("[Lifecycle] Skipping UserRequest for local environment")
	// 	return
	// }
	// userReq := quickfix.NewMessage()

	// // Use .Set() instead of .SetField() for high-level field objects
	// userReq.Header.Set(field.NewMsgType("BE"))

	// metaUN, _ := a.settings.SessionSettings()[sessionID].Setting("MetaUN")
	// metaPW, _ := a.settings.SessionSettings()[sessionID].Setting("MetaPW")

	// userReq.Body.Set(field.NewUsername(metaUN)) // Tag 553
	// userReq.Body.Set(field.NewPassword(metaPW)) // Tag 554

	// // For custom tags 923 and 924, use SetField with manual tags
	// userReq.Body.SetField(quickfix.Tag(923), quickfix.FIXString("UserReq1"))
	// userReq.Body.SetField(quickfix.Tag(924), quickfix.FIXInt(1))

	// quickfix.SendToTarget(userReq, sessionID)
}

// SubscribeAllSymbols subscribes to FIX market data for all symbols in cache
func (a *PricingApplication) SubscribeAllSymbols() {
	if a.Cache == nil {
		log.Println("[FIX Subscribe] Cache not available, cannot subscribe to symbols")
		return
	}

	ctx := context.Background()
	symbols := a.Cache.GetAllSymbols(ctx)
	if len(symbols) == 0 {
		log.Println("[FIX Subscribe] No symbols found in cache")
		return
	}

	log.Printf("[FIX Subscribe] Subscribing to %d symbols from cache", len(symbols))
	if os.Getenv("APP_ENV") == "local" {
		a.SubscribeToMarketData("XAUUSD")
	} else {
		for _, symbol := range symbols {
			if strings.Contains(symbol.Symbol, "#") || strings.Contains(symbol.Symbol, "SF") || strings.Contains(symbol.Symbol, "GBPTRY") {
				log.Printf("[FIX] Skipping symbol: %s", symbol.Symbol)
				continue
			}
			a.SubscribeToMarketData(symbol.Symbol)
		}
	}
	log.Println("[FIX Subscribe] All symbol subscriptions initiated")
}

func (a *PricingApplication) OnLogout(sessionID quickfix.SessionID) {
	log.Printf("[Lifecycle] Session logged out: %s", sessionID)

	a.mu.Lock()
	defer a.mu.Unlock()

	a.loggedOn = false

	// Clear subscription tracking so symbols get re-subscribed on reconnect
	ClearSubscribedSymbols()
}

func (a *PricingApplication) ToAdmin(msg *quickfix.Message, sessionID quickfix.SessionID) {
	msgType, err := msg.Header.GetString(field.MsgTypeField{}.Tag())
	if err != nil {
		log.Printf("[ToAdmin] Error getting message type: %v", err)
		return
	}

	log.Printf("[ToAdmin] Sending admin message type: %s", msgType)

	if msgType == string(enum.MsgType_LOGON) {
		msg.Body.Set(field.NewUsername(a.username))
		msg.Body.Set(field.NewPassword(a.password))
		log.Println("[ToAdmin] Credentials added to logon message")
	}
}

func (a *PricingApplication) ToApp(msg *quickfix.Message, sessionID quickfix.SessionID) error {
	msgType, _ := msg.MsgType()
	log.Printf("[ToApp] Sending app message type: %s", msgType)
	return nil
}

func (a *PricingApplication) FromAdmin(msg *quickfix.Message, sessionID quickfix.SessionID) quickfix.MessageRejectError {
	msgType, err := msg.MsgType()
	if err != nil {
		log.Printf("[FromAdmin] Error getting message type: %v", err)
		return nil
	}

	switch msgType {
	case string(enum.MsgType_HEARTBEAT):
		log.Println("[FromAdmin] Heartbeat received")
	case string(enum.MsgType_LOGOUT):
		log.Println("[FromAdmin] Logout received")
	case string(enum.MsgType_LOGON):
		log.Println("[FromAdmin] Logon message received")
	case string(enum.MsgType_REJECT):
		log.Printf("[FromAdmin] Reject received: %s", msg.String())
	default:
		log.Printf("[FromAdmin] Admin message type: %s", msgType)
	}
	return nil
}

func (a *PricingApplication) FromApp(msg *quickfix.Message, sessionID quickfix.SessionID) quickfix.MessageRejectError {
	msgType, err := msg.MsgType()
	if err != nil {
		log.Printf("❌ ERROR EXTRACTING MSG TYPE: %v", err)
		return nil
	}

	// Use standard log so it matches the rest of your app's output
	// log.Printf("🔥 [FROM_APP] MESSAGE RECEIVED! Type: %s", msgType)

	switch msgType {
	case "R":
		log.Printf("[QuoteRequest] Received from counterparty (ignored): %s", msg.String())
	case "S":
		log.Printf("[Quote] Received from counterparty (ignored): %s", msg.String())
	case "W":
		switch os.Getenv("FIX_SERVER") {
		case "onezero":
			go a.HandleMarketDataOneZero(msg)
		case "centroid":
			go a.HandleMarketDataCentroid(msg)
		}
	case "X":
		a.onMarketDataIncrementalRefresh(msg)
	case "Y":
		log.Printf("⚠️ REQUEST REJECTED (Y): %s", msg.String())
	case "Z":
		quoteID, _ := msg.Body.GetString(quickfix.Tag(117))
		cancelType, _ := msg.Body.GetInt(quickfix.Tag(298))

		// Tag 55 is inside NoQuoteEntries group (tag 295), not body directly
		var symbol string
		group := quickfix.NewRepeatingGroup(
			quickfix.Tag(295),
			quickfix.GroupTemplate{
				quickfix.GroupElement(quickfix.Tag(55)),
			},
		)
		if err := msg.Body.GetGroup(group); err == nil && group.Len() > 0 {
			symbol, _ = group.Get(0).GetString(quickfix.Tag(55))
		}

		log.Printf("🔥 RECEIVED 35=Z: %s", msg.String())
		log.Printf("[QuoteCancel] 35=Z quoteID=%s cancelType=%d symbol=%s (ignoring)", quoteID, cancelType, symbol)
	default:
		log.Printf("❓ UNHANDLED MSG TYPE: '%s'", msgType)
	}

	return nil
}
