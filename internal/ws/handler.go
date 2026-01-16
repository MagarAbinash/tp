package ws

import (
	"context"
	"encoding/json"
	"log"
	"strconv"

	"github.com/gofiber/contrib/websocket"
	"github.com/google/uuid"
)

type SubscriptionHandlers struct {
	SubscribeFunc   func(symbol string)
	UnsubscribeFunc func(symbol string)
}

// ServeWS godoc
// @Summary      WebSocket Connection for Market Data
// @Description  Upgrades HTTP connection to WebSocket for real-time market data streaming.
// @Description  After connection, send JSON messages to subscribe/unsubscribe to symbols.
// @Description
// @Description  **Message Format:**
// @Description  Subscribe: `{"event": "subscribe", "room_id": "EURUSD"}`
// @Description  Unsubscribe: `{"event": "unsubscribe", "room_id": "EURUSD"}`
// @Description
// @Description  **Response Format:**
// @Description  Price updates are broadcast as JSON with bid/ask prices.
// @Tags         websocket
// @Produce      json
// @Param        account_id  query     int  false  "Account ID for personalized pricing parameters"
// @Success      101  {string}  string  "Switching Protocols - WebSocket connection established"
// @Failure      400  {object}  map[string]string  "Bad Request"
// @Router       /ws [get]
func ServeWS(hub *Hub, handlers *SubscriptionHandlers) func(*websocket.Conn) {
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

	ctx := context.Background()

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

		/*
			Here we get symbo id in string when subscrive is called in message.
			First we convert it to int and then get symbol from cache.
			Then we call subscribe function to subscribe to market data for that symbol with the name and room is also generated using symbol name..
		*/
		symbolID, err := strconv.Atoi(incoming.RoomID)
		if err != nil {
			log.Println("invalid symbol ID:", err)
			continue
		}
		symbol := hub.CacheService.GetSymbolByID(ctx, symbolID)
		if symbol == nil {
			log.Println("symbol not found:", symbolID)
			continue
		}
		incoming.RoomID = symbol.Symbol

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
				Event:     "message",
				RoomID:    roomID,
				TimeFrame: incoming.TimeFrame,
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
