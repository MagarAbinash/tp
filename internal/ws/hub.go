package ws

import (
	"log"
	"sync"

	"github.com/gofiber/contrib/websocket"
)

type WSMessage struct {
	Event   string `json:"event"`
	RoomID  string `json:"room_id,omitempty"`
	Sender  string `json:"sender,omitempty"`
	Message string `json:"message"`
}

type Client struct {
	ID              string
	Conn            *websocket.Conn
	Send            chan []byte
	subscriptionsMu sync.RWMutex
	Subscriptions   map[string]bool // rooms subscribed to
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
	Clients    map[string]*Client
	clientMu   sync.RWMutex
	Register   chan *Client
	Unregister chan *Client
	Broadcast  chan Message
	Done       chan struct{}
}

type Message struct {
	RoomID string
	Data   []byte
}

func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[string]*Client),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast:  make(chan Message),
		Done:       make(chan struct{}),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case <-h.Done:
			return

		case client := <-h.Register:
			h.Clients[client.ID] = client
			// Optionally auto-subscribe to a default room:
			client.Subscribe("default")
			log.Printf("Client %s registered", client.ID)

		case client := <-h.Unregister:
			if _, ok := h.Clients[client.ID]; ok {
				close(client.Send)
				delete(h.Clients, client.ID)
				log.Printf("Client %s unregistered", client.ID)
			}

		case message := <-h.Broadcast:
			for _, client := range h.Clients {
				if client.IsSubscribed(message.RoomID) {
					select {
					case client.Send <- message.Data:
					default:
						// Client send buffer full or closed
						close(client.Send)
						delete(h.Clients, client.ID)
					}
				}
			}
		}
	}
}
