package websocket

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Topic string

const (
	TopicAlerts     Topic = "alerts"
	TopicInventory  Topic = "inventory"
	TopicOrders     Topic = "orders"
	TopicTransfers  Topic = "transfers"
	TopicNotifications Topic = "notifications"
)

type Client struct {
	Hub       *Hub
	Conn      *websocket.Conn
	Send      chan []byte
	OrgID     string
	UserID    string
	Topics    map[Topic]bool
	topicsMu  sync.Mutex
	mu        sync.Mutex
	closeOnce sync.Once
}

func NewClient(hub *Hub, conn *websocket.Conn, orgID, userID string) *Client {
	return &Client{
		Hub:    hub,
		Conn:   conn,
		Send:   make(chan []byte, 256),
		OrgID:  orgID,
		UserID: userID,
		Topics: make(map[Topic]bool),
	}
}

// closeSend closes the Send channel exactly once. Safe to call from any goroutine.
// WHY: ReadPump and WritePump can both trigger Unregister, and the hub also
// shuts down clients on context cancel. Double-close on a channel panics.
func (c *Client) closeSend() {
	c.closeOnce.Do(func() {
		close(c.Send)
	})
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister(c)
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(512 * 1024)
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		c.handleMessage(message)
	}
}

func (c *Client) handleMessage(message []byte) {
	var msg Message
	if err := json.Unmarshal(message, &msg); err != nil {
		log.Printf("Invalid message format: %v", err)
		return
	}

	switch msg.Action {
	case ActionSubscribe:
		c.topicsMu.Lock()
		for _, topic := range msg.Topics {
			c.Topics[Topic(topic)] = true
		}
		c.topicsMu.Unlock()
		c.Hub.subscribeTopic(c, msg.Topics)

	case ActionUnsubscribe:
		c.topicsMu.Lock()
		for _, topic := range msg.Topics {
			delete(c.Topics, Topic(topic))
		}
		c.topicsMu.Unlock()
		c.Hub.unsubscribeTopic(c, msg.Topics)

	default:
		log.Printf("Unknown action: %s", msg.Action)
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.mu.Lock()
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				c.mu.Unlock()
				return
			}

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				c.mu.Unlock()
				return
			}
			w.Write(message)

			if err := w.Close(); err != nil {
				c.mu.Unlock()
				return
			}
			c.mu.Unlock()

		case <-ticker.C:
			c.mu.Lock()
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				c.mu.Unlock()
				return
			}
			c.mu.Unlock()
		}
	}
}

func (c *Client) SendMessage(msg []byte) {
	select {
	case c.Send <- msg:
	default:
		log.Printf("Client send buffer full, dropping message for org=%s user=%s", c.OrgID, c.UserID)
	}
}