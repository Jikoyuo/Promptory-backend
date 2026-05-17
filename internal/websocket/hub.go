package websocket

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Hub maintains the set of active WebSocket clients and fans out messages
// to topic subscribers. It runs a single goroutine for register/unregister/
// broadcast serialization so the maps don't need fine-grained locking on the
// hot path. The mu lock protects topic membership when read by localBroadcast
// concurrently with subscribe/unsubscribe RPCs invoked from client goroutines.
type Hub struct {
	clients    map[*Client]bool
	topics     map[Topic]map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan *Message
	mu         sync.RWMutex
	redis      *redis.Client
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
}

func NewHub(redisClient *redis.Client) *Hub {
	ctx, cancel := context.WithCancel(context.Background())
	return &Hub{
		clients: make(map[*Client]bool),
		topics:  make(map[Topic]map[*Client]bool),
		// Buffer register/unregister so client goroutines don't block during
		// shutdown when the Run loop has already exited.
		register:   make(chan *Client, 64),
		unregister: make(chan *Client, 64),
		// Buffered broadcast keeps a slow Redis publish from blocking
		// other producers.
		broadcast: make(chan *Message, 256),
		redis:     redisClient,
		ctx:       ctx,
		cancel:    cancel,
	}
}

func (h *Hub) Run() {
	h.wg.Add(1)
	defer h.wg.Done()
	h.setupRedisPubSub()

	for {
		select {
		case <-h.ctx.Done():
			h.shutdownClients()
			return

		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Printf("Client registered: org=%s user=%s", client.OrgID, client.UserID)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				for topic, clients := range h.topics {
					delete(clients, client)
					if len(clients) == 0 {
						delete(h.topics, topic)
					}
				}
			}
			h.mu.Unlock()
			// Close the send channel exactly once even if Unregister is
			// invoked twice (e.g. ReadPump and WritePump both error out).
			client.closeSend()
			log.Printf("Client unregistered: org=%s user=%s", client.OrgID, client.UserID)

		case message := <-h.broadcast:
			// Marshal once outside the read lock so a slow encoder can't
			// starve register/unregister waiting on the lock.
			data, err := json.Marshal(message)
			if err != nil {
				log.Printf("Failed to marshal message: %v", err)
				continue
			}
			h.localBroadcast(message.Topics, data)
			h.redisPublish(data)
		}
	}
}

// Stop signals the hub to shut down and waits for background goroutines
// (Run, Redis subscriber) to exit. Idempotent.
func (h *Hub) Stop() {
	h.cancel()
	h.wg.Wait()
}

func (h *Hub) Register(client *Client) {
	select {
	case h.register <- client:
	case <-h.ctx.Done():
	}
}

func (h *Hub) Unregister(client *Client) {
	select {
	case h.unregister <- client:
	case <-h.ctx.Done():
	}
}

func (h *Hub) setupRedisPubSub() {
	if h.redis == nil {
		return
	}

	h.wg.Add(1)
	go func() {
		defer h.wg.Done()
		pubsub := h.redis.Subscribe(h.ctx, "ws:broadcast")
		defer pubsub.Close()

		ch := pubsub.Channel()
		for {
			select {
			case <-h.ctx.Done():
				return
			case msg, ok := <-ch:
				if !ok {
					return
				}
				h.handleRedisMessage(msg)
			}
		}
	}()
}

func (h *Hub) handleRedisMessage(msg *redis.Message) {
	var message Message
	if err := json.Unmarshal([]byte(msg.Payload), &message); err != nil {
		log.Printf("Failed to unmarshal Redis message: %v", err)
		return
	}
	data := []byte(msg.Payload)
	h.localBroadcast(message.Topics, data)
}

// localBroadcast snapshots the subscriber set for each topic under a read
// lock, then sends outside the lock. This keeps fan-out from blocking
// register/unregister on a slow client send.
func (h *Hub) localBroadcast(topics []string, data []byte) {
	for _, topic := range topics {
		t := Topic(topic)
		h.mu.RLock()
		subs := h.topics[t]
		recipients := make([]*Client, 0, len(subs))
		for client := range subs {
			recipients = append(recipients, client)
		}
		h.mu.RUnlock()

		for _, client := range recipients {
			select {
			case client.Send <- data:
			default:
				// Buffer full — drop rather than block the broadcaster.
				log.Printf("Drop msg (buffer full): org=%s user=%s", client.OrgID, client.UserID)
			}
		}
	}
}

func (h *Hub) redisPublish(data []byte) {
	if h.redis == nil {
		return
	}

	ctx, cancel := context.WithTimeout(h.ctx, 5*time.Second)
	defer cancel()

	if err := h.redis.Publish(ctx, "ws:broadcast", data).Err(); err != nil {
		log.Printf("Failed to publish to Redis: %v", err)
	}
}

func (h *Hub) BroadcastToTopic(topic Topic, message *Message) {
	select {
	case h.broadcast <- message:
	case <-h.ctx.Done():
	default:
		log.Printf("Hub broadcast queue full, dropping topic=%s", topic)
	}
}

func (h *Hub) BroadcastToOrg(orgID string, topic Topic, data interface{}) {
	message := NewBroadcastMessage(string(topic), orgID, data)
	select {
	case h.broadcast <- &message:
	case <-h.ctx.Done():
	default:
		log.Printf("Hub broadcast queue full, dropping org=%s topic=%s", orgID, topic)
	}
}

func (h *Hub) subscribeTopic(client *Client, topics []string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, topic := range topics {
		t := Topic(topic)
		if h.topics[t] == nil {
			h.topics[t] = make(map[*Client]bool)
		}
		h.topics[t][client] = true
	}
}

func (h *Hub) unsubscribeTopic(client *Client, topics []string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, topic := range topics {
		t := Topic(topic)
		if clients, ok := h.topics[t]; ok {
			delete(clients, client)
			if len(clients) == 0 {
				delete(h.topics, t)
			}
		}
	}
}

func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// shutdownClients drains the hub by closing every client's send channel.
// Called from Run when the context cancels.
func (h *Hub) shutdownClients() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients {
		client.closeSend()
	}
	h.clients = map[*Client]bool{}
	h.topics = map[Topic]map[*Client]bool{}
}
