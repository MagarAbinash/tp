package fix

import (
	"centroid-pricing/internal/ws"
	"fmt"
	"sync"

	"github.com/quickfixgo/enum"
	"github.com/quickfixgo/field"
	"github.com/quickfixgo/quickfix"
)

type PricingApplication struct {
	mu        sync.RWMutex
	sessionID quickfix.SessionID
	loggedOn  bool
	settings  *quickfix.Settings
	username  string
	password  string
	Initiator *quickfix.Initiator
	WSHub     *ws.Hub
}

func NewFixApp() *PricingApplication {
	return &PricingApplication{}
}

func (a *PricingApplication) OnCreate(sessionID quickfix.SessionID) {
	fmt.Println("[Lifecycle] Session created:", sessionID)
}
func (a *PricingApplication) OnLogon(sessionID quickfix.SessionID) {
	fmt.Println("[Lifecycle] Session logged on:", sessionID)

	a.mu.Lock()
	defer a.mu.Unlock()

	a.loggedOn = true
	a.sessionID = sessionID
}
func (a *PricingApplication) OnLogout(sessionID quickfix.SessionID) {
	fmt.Println("[Lifecycle] Session logged out:", sessionID)
	a.mu.Lock()
	defer a.mu.Unlock()

	a.loggedOn = false
}
func (a *PricingApplication) ToAdmin(msg *quickfix.Message, sessionID quickfix.SessionID) {
	fmt.Println("[ToAdmin] Sending admin message:", msg)
	msgType, _ := msg.Header.GetString(field.MsgTypeField{}.Tag())
	if msgType == string(enum.MsgType_LOGON) {
		msg.Body.Set(field.NewUsername(a.username))
		msg.Body.Set(field.NewPassword(a.password))
		fmt.Println("[ToAdmin] Sending username and password")
	}
}
func (a *PricingApplication) ToApp(msg *quickfix.Message, sessionID quickfix.SessionID) error {
	fmt.Println("[ToApp] Sending app message:", msg)
	return nil
}
func (a *PricingApplication) FromAdmin(msg *quickfix.Message, sessionID quickfix.SessionID) quickfix.MessageRejectError {
	msgType, _ := msg.MsgType()
	switch msgType {
	case string(enum.MsgType_HEARTBEAT):
		fmt.Println("[FromAdmin] Heartbeat received")
	case string(enum.MsgType_LOGOUT):
		fmt.Println("[FromAdmin] Logout received")
	case string(enum.MsgType_LOGON):
		fmt.Println("[FromAdmin] Logon message received")
	default:
		fmt.Println("[FromAdmin] Admin message type:", msgType)
	}
	return nil
}
func (a *PricingApplication) FromApp(msg *quickfix.Message, sessionID quickfix.SessionID) quickfix.MessageRejectError {
	msgType, _ := msg.MsgType()
	fmt.Printf("[FIX][%s] Received MsgType: %s", sessionID.String(), msgType)

	switch msgType {
	case "W": // MarketDataSnapshotFullRefresh
		go a.HandleMarketData(msg)
	default:
		fmt.Printf("Unhandled MsgType: %s", msgType)
	}
	return nil
}
