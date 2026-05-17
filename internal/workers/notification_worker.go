package workers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type NotificationWorker struct {
	redis      *redis.Client
	ctx        context.Context
	cancel     context.CancelFunc
	resendAPI  string
	maxRetries int
}

type Notification struct {
	ID         string            `json:"id"`
	OrgID      string            `json:"org_id"`
	UserID     string            `json:"user_id"`
	Type       string            `json:"type"`
	Email      string            `json:"email"`
	Subject    string            `json:"subject"`
	Body       string            `json:"body"`
	TemplateID string            `json:"template_id"`
	Data       map[string]string `json:"data"`
	CreatedAt  time.Time         `json:"created_at"`
	Attempts   int               `json:"attempts"`
	Status     string            `json:"status"`
}

type ResendEmailRequest struct {
	From    string            `json:"from"`
	To      []string          `json:"to"`
	Subject string            `json:"subject"`
	HTML    string            `json:"html"`
	Data    map[string]string `json:"data"`
}

type ResendEmailResponse struct {
	ID     string `json:"id"`
	Object string `json:"object"`
}

const (
	NotificationStatusPending   = "pending"
	NotificationStatusSent      = "sent"
	NotificationStatusFailed   = "failed"
)

func NewNotificationWorker(redisClient *redis.Client, resendAPI string) *NotificationWorker {
	ctx, cancel := context.WithCancel(context.Background())
	return &NotificationWorker{
		redis:      redisClient,
		ctx:        ctx,
		cancel:     cancel,
		resendAPI:  resendAPI,
		maxRetries: 5,
	}
}

func (w *NotificationWorker) Start() {
	go w.run()
	log.Println("Notification worker started")
}

func (w *NotificationWorker) Stop() {
	w.cancel()
	log.Println("Notification worker stopped")
}

func (w *NotificationWorker) run() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-w.ctx.Done():
			return
		case <-ticker.C:
			w.processPendingNotifications()
		}
	}
}

func (w *NotificationWorker) processPendingNotifications() {
	ctx, cancel := context.WithTimeout(w.ctx, 5*time.Minute)
	defer cancel()

	notifications := w.getPendingNotifications(ctx)
	for _, notification := range notifications {
		w.processNotification(ctx, notification, 0)
	}
}

func (w *NotificationWorker) getPendingNotifications(ctx context.Context) []Notification {
	if w.redis == nil {
		return nil
	}

	pattern := "notification:pending:*"
	keys, err := w.redis.Keys(ctx, pattern).Result()
	if err != nil {
		log.Printf("Failed to get pending notifications: %v", err)
		return nil
	}

	var notifications []Notification
	for _, key := range keys {
		data, err := w.redis.HGetAll(ctx, key).Result()
		if err != nil {
			continue
		}

		notification := w.parseNotification(data)
		if notification.Attempts < w.maxRetries {
			notifications = append(notifications, notification)
		}
	}

	return notifications
}

func (w *NotificationWorker) parseNotification(data map[string]string) Notification {
	n := Notification{Status: NotificationStatusPending}

	if val, ok := data["id"]; ok {
		n.ID = val
	}
	if val, ok := data["email"]; ok {
		n.Email = val
	}
	if val, ok := data["subject"]; ok {
		n.Subject = val
	}
	if val, ok := data["body"]; ok {
		n.Body = val
	}
	if val, ok := data["template_id"]; ok {
		n.TemplateID = val
	}
	if val, ok := data["attempts"]; ok {
		if i, err := strconv.Atoi(val); err == nil {
			n.Attempts = i
		}
	}

	return n
}

func (w *NotificationWorker) processNotification(ctx context.Context, notification Notification, attempt int) {
	err := w.sendEmail(ctx, notification)
	if err != nil {
		log.Printf("Failed to send notification %s: %v", notification.ID, err)

		if attempt < w.maxRetries {
			backoff := w.calculateBackoff(attempt)
			go func() {
				time.Sleep(backoff)
				w.processNotification(context.Background(), notification, attempt+1)
			}()
		} else {
			w.markAsFailed(ctx, notification)
		}
		return
	}

	w.markAsSent(ctx, notification)
}

func (w *NotificationWorker) calculateBackoff(attempt int) time.Duration {
	exponential := time.Duration(1<<uint(attempt)) * time.Second
	maxBackoff := 5 * time.Minute

	if exponential > maxBackoff {
		return maxBackoff
	}
	return exponential
}

func (w *NotificationWorker) sendEmail(ctx context.Context, notification Notification) error {
	if w.resendAPI == "" {
		log.Printf("Resend API not configured, skipping email to %s", notification.Email)
		return nil
	}

	reqBody := ResendEmailRequest{
		From:    "StockWise <notifications@stockwise.io>",
		To:      []string{notification.Email},
		Subject: notification.Subject,
		HTML:    notification.Body,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", w.resendAPI+"/emails", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+w.getResendAPIKey())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("resend API returned status %d", resp.StatusCode)
	}

	return nil
}

func (w *NotificationWorker) getResendAPIKey() string {
	return ""
}

func (w *NotificationWorker) markAsSent(ctx context.Context, notification Notification) {
	if w.redis == nil {
		return
	}

	key := fmt.Sprintf("notification:%s:%s", NotificationStatusSent, notification.ID)
	data := map[string]interface{}{
		"id":         notification.ID,
		"email":      notification.Email,
		"subject":    notification.Subject,
		"sent_at":    time.Now().UTC().Format(time.RFC3339),
	}

	w.redis.HSet(ctx, key, data)
	w.redis.Del(ctx, "notification:"+NotificationStatusPending+":"+notification.ID)

	log.Printf("Notification %s sent successfully", notification.ID)
}

func (w *NotificationWorker) markAsFailed(ctx context.Context, notification Notification) {
	if w.redis == nil {
		return
	}

	key := fmt.Sprintf("notification:%s:%s", NotificationStatusFailed, notification.ID)
	data := map[string]interface{}{
		"id":         notification.ID,
		"email":      notification.Email,
		"subject":    notification.Subject,
		"failed_at":  time.Now().UTC().Format(time.RFC3339),
		"attempts":   notification.Attempts,
	}

	w.redis.HSet(ctx, key, data)
	w.redis.Del(ctx, "notification:"+NotificationStatusPending+":"+notification.ID)

	log.Printf("Notification %s marked as failed", notification.ID)
}

func (w *NotificationWorker) QueueNotification(ctx context.Context, notification Notification) error {
	if w.redis == nil {
		return fmt.Errorf("redis not configured")
	}

	key := fmt.Sprintf("notification:%s:%s", NotificationStatusPending, notification.ID)
	data := map[string]interface{}{
		"id":          notification.ID,
		"org_id":      notification.OrgID,
		"user_id":     notification.UserID,
		"email":       notification.Email,
		"subject":     notification.Subject,
		"body":       notification.Body,
		"template_id": notification.TemplateID,
		"created_at":  notification.CreatedAt.UTC().Format(time.RFC3339),
		"attempts":    0,
		"status":      NotificationStatusPending,
	}

	return w.redis.HSet(ctx, key, data).Err()
}