package fix

import (
	"centroid-pricing/internal/cache"
	db "centroid-pricing/internal/database"
	utils "centroid-pricing/internal/utility"
	"centroid-pricing/internal/worker"
	"centroid-pricing/internal/ws"
	"log"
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
	// if a.Cache == nil {
	// 	log.Println("[FIX Subscribe] Cache not available, cannot subscribe to symbols")
	// 	return
	// }

	// ctx := context.Background()
	// symbols := a.Cache.GetAllSymbols(ctx)
	// if len(symbols) == 0 {
	// 	log.Println("[FIX Subscribe] No symbols found in cache")
	// 	return
	// }

	// log.Printf("[FIX Subscribe] Subscribing to %d symbols from cache", len(symbols))
	// for _, symbol := range symbols {
	// 	a.SubscribeToMarketData(symbol.Symbol)
	// }

	// Just for testing Remove later
	a.SubscribeToMarketData("XAUUSD")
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
	// 1. USE FMT.PRINTLN TO BYPASS ALL CUSTOM LOGGERS
	utils.LogInfo("🔥 FROM_APP FIRED! MESSAGE RECEIVED 🔥")
	utils.LogInfo("SESSION: %s", sessionID.String())
	utils.LogInfo("RAW MESSAGE: %s", msg.String())

	msgType, err := msg.MsgType()
	if err != nil {
		utils.LogError("❌ ERROR EXTRACTING MSG TYPE: %v", err)
		return nil
	}

	utils.LogInfo("🎯 MSG TYPE PARSED AS: '%s'\n", msgType)

	switch msgType {
	case "W":
		utils.LogInfo("✅ ROUTING TO FULL REFRESH HANDLER (W)")
		go a.HandleMarketData(msg)
	case "X":
		utils.LogInfo("✅ ROUTING TO INCREMENTAL REFRESH HANDLER (X)")
		// Running synchronously temporarily to catch any panics
		a.onMarketDataIncrementalRefresh(msg)
	case "Y":
		utils.LogInfo("⚠️ REQUEST REJECTED (Y)")
	default:
		utils.LogInfo("❓ UNHANDLED MSG TYPE: '%s'\n", msgType)
	}

	utils.LogInfo("=================================================")
	return nil
}
