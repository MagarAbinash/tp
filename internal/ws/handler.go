package ws

import (
	"centroid-pricing/internal/cache"
	"context"
	"encoding/json"
	"log"
	"strconv"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/google/uuid"
)

type SubscriptionHandlers struct {
	SubscribeFunc   func(symbol string)
	UnsubscribeFunc func(symbol string)
}

// ServeWS handles new WebSocket connections.
// It extracts account_id from query params and loads account parameters from cache.
// Usage: ws://host/ws?account_id=1001
func ServeWS(hub *Hub, handlers *SubscriptionHandlers, cacheService cache.Service) func(*websocket.Conn) {
	return func(conn *websocket.Conn) {
		// Extract account_id from query params
		accountIDStr := conn.Query("account_id", "0")
		accountID, err := strconv.Atoi(accountIDStr)
		if err != nil {
			log.Printf("Invalid account_id: %s, using default (no adjustments)", accountIDStr)
			accountID = 0
		}

		client := &Client{
			ID:            uuid.New().String(),
			AccountID:     accountID,
			Conn:          conn,
			Send:          make(chan []byte, ClientSendBufferSize),
			Subscriptions: make(map[string]bool),
		}

		// Load account parameters from cache if account ID is provided
		if accountID > 0 && cacheService != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			params, err := cacheService.GetAccountParams(ctx, accountID)
			if err != nil {
				log.Printf("Could not load account params for account %d: %v", accountID, err)
			} else {
				client.Params = params
				log.Printf("Loaded account params for account %d", accountID)
			}
		}

		select {
		case hub.Register <- client:
		case <-hub.Done:
			err := conn.Close()
			if err != nil {
				log.Printf("Error closing connection: %v", err)
			}
			return
		}

		go client.writePump()
		client.readPump(hub, handlers)
	}
}

func (c *Client) readPump(hub *Hub, handlers *SubscriptionHandlers) {
	defer func() {
		select {
		case hub.Unregister <- c:
		case <-hub.Done:
		}
		c.Conn.Close()
	}()

	for {
		_, msg, err := c.Conn.ReadMessage()
		if err != nil {
			log.Println("read error:", err)
			break
		}

		var incoming WSMessage
		if err := json.Unmarshal(msg, &incoming); err != nil {
			log.Println("invalid JSON:", err)
			continue
		}

		switch incoming.Event {
		case "subscribe":
			if incoming.RoomID != "" {
				c.Subscribe(incoming.RoomID)
				log.Printf("Client %s subscribed to %s", c.ID, incoming.RoomID)
				if handlers != nil && handlers.SubscribeFunc != nil {
					go handlers.SubscribeFunc(incoming.RoomID)
				}
			}
		case "unsubscribe":
			if incoming.RoomID != "" {
				c.Unsubscribe(incoming.RoomID)
				log.Printf("Client %s unsubscribed from %s", c.ID, incoming.RoomID)
				if handlers != nil && handlers.UnsubscribeFunc != nil {
					handlers.UnsubscribeFunc(incoming.RoomID)
				}
			}
		case "message":
			roomID := incoming.RoomID
			if roomID == "" {
				roomID = "default"
			}
			outgoing, err := json.Marshal(WSMessage{
				Event:   "message",
				RoomID:  roomID,
				Sender:  c.ID,
				Message: incoming.Message,
			})
			if err != nil {
				log.Println("marshal error:", err)
				continue
			}

			select {
			case hub.Broadcast <- Message{RoomID: roomID, Data: outgoing}:
			case <-hub.Done:
				return
			}
		default:
			log.Printf("Unknown event: %s", incoming.Event)
		}
	}
}

func (c *Client) writePump() {
	defer func(Conn *websocket.Conn) {
		err := Conn.Close()
		if err != nil {
			log.Println("write close error:", err)
		}
	}(c.Conn)

	for msg := range c.Send {
		if err := c.Conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			log.Println("write error:", err)
			break
		}
	}
}
