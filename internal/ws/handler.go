package ws

import (
	"encoding/json"
	"log"

	"github.com/gofiber/contrib/websocket"
	"github.com/google/uuid"
)

type SubscriptionHandlers struct {
	SubscribeFunc   func(symbol string)
	UnsubscribeFunc func(symbol string)
}

func ServeWS(hub *Hub, handlers *SubscriptionHandlers) func(*websocket.Conn) {
	return func(conn *websocket.Conn) {
		client := &Client{
			ID:            uuid.New().String(),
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
