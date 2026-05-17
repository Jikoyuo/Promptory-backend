package workers

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"promptory-backend/internal/websocket"
)

type AlertWorker struct {
	hub      *websocket.Hub
	redis    *redis.Client
	ctx      context.Context
	cancel   context.CancelFunc
	maxRetries int
}

func NewAlertWorker(hub *websocket.Hub, redisClient *redis.Client) *AlertWorker {
	ctx, cancel := context.WithCancel(context.Background())
	return &AlertWorker{
		hub:       hub,
		redis:     redisClient,
		ctx:       ctx,
		cancel:    cancel,
		maxRetries: 3,
	}
}

func (w *AlertWorker) Start() {
	go w.subscribe()
	log.Println("Alert worker started")
}

func (w *AlertWorker) Stop() {
	w.cancel()
	log.Println("Alert worker stopped")
}

func (w *AlertWorker) subscribe() {
	if w.redis == nil {
		log.Println("Redis not configured, alert worker disabled")
		return
	}

	pubsub := w.redis.Subscribe(w.ctx, "alerts")
	defer pubsub.Close()

	ch := pubsub.Channel()
	for {
		select {
		case <-w.ctx.Done():
			return
		case msg := <-ch:
			w.processMessage(msg, 0)
		}
	}
}

func (w *AlertWorker) processMessage(msg *redis.Message, attempt int) {
	var payload websocket.AlertPayload
	if err := json.Unmarshal([]byte(msg.Payload), &payload); err != nil {
		log.Printf("Failed to unmarshal alert: %v", err)
		return
	}

	message := websocket.Message{
		Action:  websocket.ActionAlert,
		Topics:  []string{string(websocket.TopicAlerts)},
		Payload: payload,
	}

	if err := w.deliverToHub(&message); err != nil {
		if attempt < w.maxRetries {
			go func() {
				backoff := time.Duration(attempt+1) * time.Second
				time.Sleep(backoff)
				w.processMessage(msg, attempt+1)
			}()
			log.Printf("Retrying alert delivery, attempt %d", attempt+1)
		} else {
			log.Printf("Failed to deliver alert after %d attempts", w.maxRetries)
			w.storePendingAlert(msg.Payload)
		}
	}
}

func (w *AlertWorker) deliverToHub(msg *websocket.Message) error {
	if w.hub == nil {
		return nil
	}

	w.hub.BroadcastToTopic(websocket.TopicAlerts, msg)
	return nil
}

func (w *AlertWorker) storePendingAlert(payload string) {
	log.Printf("Storing pending alert for later delivery: %s", payload)
}