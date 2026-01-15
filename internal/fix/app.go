package fix

import (
	"centroid-pricing/internal/cache"
	db "centroid-pricing/internal/database"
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

func (a *PricingApplication) OnCreate(sessionID quickfix.SessionID) {
	log.Printf("[Lifecycle] Session created: %s", sessionID)
}

func (a *PricingApplication) OnLogon(sessionID quickfix.SessionID) {
	log.Printf("[Lifecycle] Session logged on: %s", sessionID)

	a.mu.Lock()
	defer a.mu.Unlock()

	a.loggedOn = true
	a.sessionID = sessionID

	//a.SubscribeToMarketData("XAUUSD")
}

func (a *PricingApplication) OnLogout(sessionID quickfix.SessionID) {
	log.Printf("[Lifecycle] Session logged out: %s", sessionID)

	a.mu.Lock()
	defer a.mu.Unlock()

	a.loggedOn = false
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
		log.Printf("[FromApp] Error getting message type: %v", err)
		return quickfix.NewMessageRejectError("Unable to get message type", 0, nil)
	}

	//log.Printf("[FIX][%s] Received MsgType: %s", sessionID.String(), msgType)

	switch msgType {
	case "W": // MarketDataSnapshotFullRefresh
		go a.HandleMarketData(msg)
	case "Y": // MarketDataRequestReject
		log.Printf("[FIX] MarketDataRequestReject received: %s", msg.String())
	default:
		log.Printf("[FIX] Unhandled MsgType: %s", msgType)
	}
	return nil
}
