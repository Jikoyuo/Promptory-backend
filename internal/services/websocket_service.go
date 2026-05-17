//go:build wip
// +build wip

package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"promptory-backend/internal/errors"
)

// WebSocketService manages WebSocket connections and message broadcasting
type WebSocketService struct {
	hub       *Hub
	redisClient RedisClient
	mu        sync.RWMutex
}

// Hub maintains active WebSocket client connections
type Hub struct {
	clients    map[*Client]bool
	broadcast  chan Message
	register   chan *Client
	unregister chan *Client
	orgTopics  map[string]map[*Client]bool
	mu         sync.RWMutex
}

// Client represents a WebSocket client connection
type Client struct {
	hub       *Hub
	conn      WebSocketConn
	send      chan []byte
	orgID     string
	userID    string
	id        string
}

// WebSocketConn interface for WebSocket connections
type WebSocketConn interface {
	ReadMessage() (messageType int, p []byte, err error)
	WriteMessage(messageType int, data []byte) error
	Close() error
	SetReadDeadline(t time.Time) error
	SetWriteDeadline(t time.Time) error
}

// Message represents a WebSocket message
type Message struct {
	Type      string                 `json:"type"`
	Topic     string                 `json:"topic,omitempty"`
	Payload   interface{}            `json:"payload"`
	OrgID     string                 `json:"org_id,omitempty"`
	UserID    string                 `json:"user_id,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

// NewWebSocketService creates a new WebSocket service
func NewWebSocketService(redisClient RedisClient) *WebSocketService {
	return &WebSocketService{
		hub:         NewHub(redisClient),
		redisClient: redisClient,
	}
}

// NewHub creates a new WebSocket hub
func NewHub(redisClient RedisClient) *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan Message, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		orgTopics:  make(map[string]map[*Client]bool),
	}
}

// Run starts the hub's event loop
func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			if h.orgTopics[client.orgID] == nil {
				h.orgTopics[client.orgID] = make(map[*Client]bool)
			}
			h.orgTopics[client.orgID][client] = true
			h.mu.Unlock()

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				delete(h.orgTopics[client.orgID], client)
				close(client.send)
			}
			h.mu.Unlock()

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				if message.OrgID == "" || client.orgID == message.OrgID {
					select {
					case client.send <- mustMarshal(message):
					default:
						close(client.send)
						delete(h.clients, client)
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

// Register registers a new client connection
func (h *Hub) Register(client *Client) {
	h.register <- client
}

// Unregister unregisters a client connection
func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

// SubscribeTopic subscribes a client to a topic
func (s *WebSocketService) SubscribeTopic(client *Client, topic string) error {
	if topic == "" {
		return errors.NewValidationError("topic", "topic is required")
	}

	client.topics = append(client.topics, topic)
	return nil
}

// BroadcastToOrg sends a message to all clients in an organization
func (s *WebSocketService) BroadcastToOrg(orgID string, msgType string, payload interface{}) {
	message := Message{
		Type:      msgType,
		Topic:     fmt.Sprintf("org:%s", orgID),
		Payload:   payload,
		OrgID:     orgID,
		Timestamp: time.Now(),
	}

	select {
	case s.hub.broadcast <- message:
	default:
		log.Printf("Broadcast buffer full, message dropped for org %s", orgID)
	}
}

// BroadcastAlert broadcasts an alert to all clients in an organization
func (s *WebSocketService) BroadcastAlert(ctx context.Context, orgID string, alert interface{}) {
	s.BroadcastToOrg(orgID, "alert", alert)
}

// BroadcastNotification broadcasts a notification to all clients in an organization
func (s *WebSocketService) BroadcastNotification(ctx context.Context, orgID string, notification interface{}) {
	s.BroadcastToOrg(orgID, "notification", notification)
}

// BroadcastTransferUpdate broadcasts transfer status update
func (s *WebSocketService) BroadcastTransferUpdate(ctx context.Context, orgID string, transfer interface{}) {
	s.BroadcastToOrg(orgID, "transfer_update", transfer)
}

// SendToUser sends a message to a specific user
func (s *WebSocketService) SendToUser(userID string, msgType string, payload interface{}) {
	message := Message{
		Type:      msgType,
		Payload:   payload,
		UserID:    userID,
		Timestamp: time.Now(),
	}

	s.hub.mu.RLock()
	defer s.hub.mu.RUnlock()

	for client := range s.hub.clients {
		if client.userID == userID {
			select {
			case client.send <- mustMarshal(message):
			default:
				log.Printf("Failed to send message to user %s", userID)
			}
		}
	}
}

// GetConnectedClients returns count of connected clients for an organization
func (s *WebSocketService) GetConnectedClients(orgID string) int {
	s.hub.mu.RLock()
	defer s.hub.mu.RUnlock()

	count := 0
	for client := range s.hub.clients {
		if client.orgID == orgID {
			count++
		}
	}
	return count
}

// ClientTopics tracks client subscriptions
type Client struct {
	hub    *Hub
	conn   WebSocketConn
	send   chan []byte
	orgID  string
	userID string
	id     string
	topics []string
	mu     sync.Mutex
}

// ReadPump pumps messages from the WebSocket connection to the hub
func (c *Client) ReadPump(ctx context.Context) {
	defer func() {
		c.hub.Unregister(c)
		c.conn.Close()
	}()

	for {
		_, messageBytes, err := c.conn.ReadMessage()
		if err != nil {
			break
		}

		var msg Message
		if err := json.Unmarshal(messageBytes, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case "subscribe":
			if msg.Topic != "" {
				c.topics = append(c.topics, msg.Topic)
			}
		case "unsubscribe":
			c.removeTopic(msg.Topic)
		}
	}
}

// WritePump pumps messages from the hub to the WebSocket connection
func (c *Client) WritePump(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case message, ok := <-c.send:
			if !ok {
				c.conn.WriteMessage(1, []byte{})
				return
			}

			c.mu.Lock()
			if err := c.conn.WriteMessage(1, message); err != nil {
				c.mu.Unlock()
				return
			}
			c.mu.Unlock()

		case <-ticker.C:
			c.mu.Lock()
			if err := c.conn.WriteMessage(1, []byte(`{"type":"ping"}`)); err != nil {
				c.mu.Unlock()
				return
			}
			c.mu.Unlock()
		}
	}
}

// removeTopic removes a topic from client's subscriptions
func (c *Client) removeTopic(topic string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, t := range c.topics {
		if t == topic {
			c.topics = append(c.topics[:i], c.topics[i+1:]...)
			return
		}
	}
}

// HasTopic checks if client is subscribed to a topic
func (c *Client) HasTopic(topic string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, t := range c.topics {
		if t == topic {
			return true
		}
	}
	return false
}

// HandleRedisSubscription listens for Redis pub/sub messages and broadcasts to WebSocket clients
func (s *WebSocketService) HandleRedisSubscription(ctx context.Context, orgID string) {
	// Stub implementation - in production this would use Redis pub/sub subscriber
	// channel := fmt.Sprintf("alerts:%s", orgID)
	log.Printf("WebSocket service listening for Redis messages on org: %s", orgID)
}