package ws

import (
	"centroid-pricing/internal/cache"
	"centroid-pricing/internal/models"
	"centroid-pricing/internal/params"
	"context"
	"encoding/json"
	"log"
	"sync"

	"github.com/gofiber/contrib/websocket"
)

const (
	ClientSendBufferSize = 10000
)

var (
	GetLastMinuteBar func(ctx context.Context, symbolID int, timeframe string) (*models.MinuteBar, error)
)

type WSMessage struct {
	Event     string `json:"a"`
	RoomID    string `json:"id"`
	TimeFrame string `json:"tf"`
}

type Client struct {
	ID              string
	AccountID       int // Trading account ID
	Conn            *websocket.Conn
	Send            chan []byte
	sendMu          sync.Mutex
	isClosed        bool
	subscriptionsMu sync.RWMutex
	Subscriptions   map[string]bool // rooms subscribed to
	TimeFrame       string
}

func (c *Client) TrySend(msg []byte) bool {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()
	if c.isClosed {
		return false
	}
	select {
	case c.Send <- msg:
		return true
	default:
		return false
	}
}

func (c *Client) closeSend() {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()
	if !c.isClosed {
		c.isClosed = true
		close(c.Send)
	}
}

func (c *Client) Subscribe(roomID string) {
	c.subscriptionsMu.Lock()
	defer c.subscriptionsMu.Unlock()
	if c.Subscriptions == nil {
		c.Subscriptions = make(map[string]bool)
	}
	c.Subscriptions[roomID] = true
}

func (c *Client) Unsubscribe(roomID string) {
	c.subscriptionsMu.Lock()
	defer c.subscriptionsMu.Unlock()
	delete(c.Subscriptions, roomID)
}

func (c *Client) IsSubscribed(roomID string) bool {
	c.subscriptionsMu.RLock()
	defer c.subscriptionsMu.RUnlock()
	return c.Subscriptions[roomID]
}

func (h *Hub) HasSubscribers(symbol string) bool {
	h.clientMu.RLock()
	defer h.clientMu.RUnlock()

	for _, client := range h.Clients {
		if client.IsSubscribed(symbol) {
			return true
		}
	}
	return false
}

type Hub struct {
	Clients        map[string]*Client
	clientMu       sync.RWMutex
	Register       chan *Client
	Unregister     chan *Client
	Broadcast      chan Message
	Done           chan struct{}
	CacheService   cache.Service   // For symbol lookups
	ParamsResolver params.Resolver // For resolved account params (cache + API fallback)
}

type Message struct {
	RoomID string
	Data   []byte
}

func NewHub(cacheService cache.Service, paramsResolver params.Resolver) *Hub {
	return &Hub{
		Clients:        make(map[string]*Client),
		Register:       make(chan *Client),
		Unregister:     make(chan *Client),
		Broadcast:      make(chan Message),
		Done:           make(chan struct{}, 1),
		CacheService:   cacheService,
		ParamsResolver: paramsResolver,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case <-h.Done:
			log.Println("Hub shutting down")
			h.closeAllClients()
			return

		case client := <-h.Register:
			h.clientMu.Lock()
			h.Clients[client.ID] = client
			h.clientMu.Unlock()
			// Optionally auto-subscribe to a default room:
			client.Subscribe("default")
			log.Printf("Client %s registered", client.ID)

		case client := <-h.Unregister:
			h.clientMu.Lock()
			if _, ok := h.Clients[client.ID]; ok {
				client.closeSend()
				delete(h.Clients, client.ID)
				log.Printf("Client %s unregistered", client.ID)
			}
			h.clientMu.Unlock()

		case message := <-h.Broadcast:
			h.clientMu.RLock()
			clients := make([]*Client, 0, len(h.Clients))
			for _, client := range h.Clients {
				clients = append(clients, client)
			}
			h.clientMu.RUnlock()

			// Parse the raw tick data once
			var baseTick models.TickDataEnriched
			if err := json.Unmarshal(message.Data, &baseTick); err != nil {
				log.Printf("Failed to unmarshal tick data: %v", err)
				continue
			}

			ctx := context.Background()
			symbol := h.CacheService.GetSymbolByID(ctx, baseTick.ID)

			for _, client := range clients {
				if client.IsSubscribed(message.RoomID) {
					account := h.CacheService.GetAccount(ctx, client.AccountID)
					if account == nil {
						log.Printf("Failed to get account for client %s", client.ID)
						continue
					}

					symbolGroup := h.CacheService.GetSymbolGroupParam(ctx, account.GroupID, baseTick.ID)
					if symbolGroup == nil {
						log.Printf("Failed to get symbol group param for client %s", client.ID)
						continue
					}
					params := h.ParamsResolver.GetResolvedParams(ctx, client.AccountID, baseTick.ID)
					bar, err := GetLastMinuteBar(context.Background(), baseTick.ID, client.TimeFrame)
					if err == nil && bar != nil {
						baseTick.Bar.Open = bar.OpenBid
						baseTick.Bar.High = bar.HighBid
						baseTick.Bar.Low = bar.LowBid
						baseTick.Bar.Close = bar.CloseBid
					}

					// Apply per-client price adjustments
					adjustedTick := AdjustPrice(baseTick, params, symbol)
					adjustedData, err := json.Marshal(adjustedTick)
					if err != nil {
						log.Printf("Failed to marshal adjusted tick: %v", err)
						continue
					}

					if !client.TrySend(adjustedData) {
						// Client send buffer full or closed
						h.clientMu.Lock()
						if _, ok := h.Clients[client.ID]; ok {
							client.closeSend()
							delete(h.Clients, client.ID)
							log.Printf("Client %s removed due to full buffer", client.ID)
						}
						h.clientMu.Unlock()
					}
				}
			}
		}
	}
}

func (h *Hub) Shutdown() {
	select {
	case h.Done <- struct{}{}:
	default:
	}
}

func (h *Hub) closeAllClients() {
	h.clientMu.Lock()
	defer h.clientMu.Unlock()

	for _, client := range h.Clients {
		client.closeSend()
		if err := client.Conn.Close(); err != nil {
			log.Printf("Error closing client %s connection: %v", client.ID, err)
		}
	}
	h.Clients = make(map[string]*Client)
	log.Println("All clients closed")
}

// BroadcastTick sends a tick to all subscribed clients concurrently, bypassing the central broadcast channel.
func (h *Hub) BroadcastTick(baseTick *models.TickDataEnriched) {
	if baseTick == nil {
		return
	}

	h.clientMu.RLock()
	var clients []*Client
	for _, client := range h.Clients {
		if client.IsSubscribed(baseTick.Symbol) {
			clients = append(clients, client)
		}
	}
	h.clientMu.RUnlock()

	if len(clients) == 0 {
		return
	}

	// Process clients concurrently to avoid blocking the caller (FIX handler)
	go func() {
		ctx := context.Background()
		symbol := h.CacheService.GetSymbolByID(ctx, baseTick.ID)

		for _, client := range clients {
			account := h.CacheService.GetAccount(ctx, client.AccountID)
			if account == nil {
				continue
			}

			symbolGroup := h.CacheService.GetSymbolGroupParam(ctx, account.GroupID, baseTick.ID)
			if symbolGroup == nil {
				continue
			}

			params := h.ParamsResolver.GetResolvedParams(ctx, client.AccountID, baseTick.ID)
			bar, err := GetLastMinuteBar(context.Background(), baseTick.ID, client.TimeFrame)

			// Make a copy to avoid mutating the original tick across clients
			tickCopy := *baseTick

			if err == nil && bar != nil {
				tickCopy.Bar.Open = bar.OpenBid
				tickCopy.Bar.High = bar.HighBid
				tickCopy.Bar.Low = bar.LowBid
				tickCopy.Bar.Close = bar.CloseBid
			}

			// Apply per-client price adjustments
			adjustedTick := AdjustPrice(tickCopy, params, symbol)
			adjustedData, err := json.Marshal(adjustedTick)
			if err != nil {
				log.Printf("Failed to marshal adjusted tick: %v", err)
				continue
			}

			if !client.TrySend(adjustedData) {
				// Client send buffer full or closed
				h.clientMu.Lock()
				if _, ok := h.Clients[client.ID]; ok {
					client.closeSend()
					delete(h.Clients, client.ID)
					log.Printf("Client %s removed due to full buffer", client.ID)
				}
				h.clientMu.Unlock()
			}
		}
	}()
}
