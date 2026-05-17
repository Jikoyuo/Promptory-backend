//go:build wip
// +build wip

package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"promptory-backend/internal/models"
	"promptory-backend/internal/repository"
)

// NotificationService handles in-app notifications and email sending
type NotificationService struct {
	notificationRepo *repository.NotificationRepository
	redisClient      RedisClient
	resendAPIKey     string
}

// NewNotificationService creates a new notification service
func NewNotificationService(
	notificationRepo *repository.NotificationRepository,
	redisClient RedisClient,
	resendAPIKey string,
) *NotificationService {
	return &NotificationService{
		notificationRepo: notificationRepo,
		redisClient:      redisClient,
		resendAPIKey:     resendAPIKey,
	}
}

// CreateNotification creates a new notification record
func (s *NotificationService) CreateNotification(ctx context.Context, notification *models.Notification) error {
	if err := s.notificationRepo.Create(ctx, notification); err != nil {
		return fmt.Errorf("failed to create notification: %w", err)
	}

	s.publishToWebSocket(ctx, notification)

	return nil
}

// GetUnreadNotifications retrieves all unread notifications for a user
func (s *NotificationService) GetUnreadNotifications(ctx context.Context, userID uint) ([]models.Notification, error) {
	return s.notificationRepo.GetUnreadByUser(ctx, userID)
}

// MarkAsRead marks a notification as read
func (s *NotificationService) MarkAsRead(ctx context.Context, notificationID uint) error {
	return s.notificationRepo.MarkAsRead(ctx, notificationID)
}

// MarkAllAsRead marks all notifications for a user as read
func (s *NotificationService) MarkAllAsRead(ctx context.Context, userID uint) error {
	notifications, err := s.notificationRepo.GetUnreadByUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get unread notifications: %w", err)
	}

	for _, n := range notifications {
		if err := s.notificationRepo.MarkAsRead(ctx, n.ID); err != nil {
			log.Printf("Failed to mark notification %d as read: %v", n.ID, err)
		}
	}

	return nil
}

// SendEmail sends an email via Resend API (stub implementation)
func (s *NotificationService) SendEmail(ctx context.Context, req EmailRequest) error {
	if s.resendAPIKey == "" {
		log.Println("Resend API key not configured, skipping email send")
		return nil
	}

	emailPayload := map[string]interface{}{
		"from":    req.From,
		"to":      req.To,
		"subject": req.Subject,
		"html":    req.HTML,
		"text":    req.Text,
	}

	if err := s.callResendAPI(ctx, emailPayload); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	log.Printf("Email sent successfully to %s: %s", req.To, req.Subject)
	return nil
}

// callResendAPI makes API call to Resend (stub with exponential backoff)
func (s *NotificationService) callResendAPI(ctx context.Context, payload map[string]interface{}) error {
	maxRetries := 3
	baseDelay := time.Millisecond * 100

	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			delay := baseDelay * time.Duration(1<<uint(attempt-1))
			time.Sleep(delay)
		}

		// Stub implementation - in production this would make actual HTTP call
		// resp, err := http.Post("https://api.resend.com/emails", "application/json", bytes.NewBuffer(jsonPayload))

		if attempt == maxRetries-1 {
			log.Printf("Resend API call failed after %d attempts", maxRetries)
			return fmt.Errorf("Resend API call failed after %d attempts", maxRetries)
		}
	}

	return nil
}

// SendLowStockAlert sends email notification for low stock alert
func (s *NotificationService) SendLowStockAlert(ctx context.Context, orgID uint, productName string, productID, warehouseName string, currentQty, reorderPoint int) error {
	subject := fmt.Sprintf("Low Stock Alert: %s", productName)
	html := fmt.Sprintf(`
		<h2>Low Stock Alert</h2>
		<p>Product <strong>%s</strong> in warehouse <strong>%s</strong> has reached low stock level.</p>
		<ul>
			<li>Current Quantity: %d</li>
			<li>Reorder Point: %d</li>
		</ul>
		<p>Please review and create a purchase order if needed.</p>
	`, productName, warehouseName, currentQty, reorderPoint)

	return s.SendEmail(ctx, EmailRequest{
		To:      "",
		Subject: subject,
		HTML:    html,
	})
}

// SendTransferNotification sends notification about transfer status change
func (s *NotificationService) SendTransferNotification(ctx context.Context, orgID uint, transferRef, status, userEmail string) error {
	subject := fmt.Sprintf("Transfer %s Status Update", transferRef)
	html := fmt.Sprintf(`
		<h2>Transfer Status Update</h2>
		<p>Transfer <strong>%s</strong> has been updated to status: <strong>%s</strong></p>
	`, transferRef, status)

	return s.SendEmail(ctx, EmailRequest{
		To:      userEmail,
		Subject: subject,
		HTML:    html,
	})
}

// publishToWebSocket publishes notification to WebSocket clients
func (s *NotificationService) publishToWebSocket(ctx context.Context, notification *models.Notification) {
	if s.redisClient == nil {
		return
	}

	payload := map[string]interface{}{
		"type":         "notification",
		"notification": notification,
		"timestamp":    time.Now(),
	}

	channel := fmt.Sprintf("notifications:%d", notification.OrgID)
	if err := s.redisClient.Publish(ctx, channel, payload); err != nil {
		log.Printf("Failed to publish notification to WebSocket: %v", err)
	}
}

// NotificationPayload represents WebSocket notification message
type NotificationPayload struct {
	Type         string                 `json:"type"`
	Notification *models.Notification    `json:"notification"`
	Timestamp    time.Time              `json:"timestamp"`
}

// EmailRequest represents email request parameters
type EmailRequest struct {
	From    string
	To      string
	Subject string
	HTML    string
	Text    string
}

// GetNotificationHistory retrieves notification history for a user
func (s *NotificationService) GetNotificationHistory(ctx context.Context, userID uint, pagination repository.Pagination) ([]models.Notification, int64, error) {
	return s.notificationRepo.GetByUserWithPagination(ctx, userID, pagination)
}

// GetUnreadCount returns count of unread notifications
func (s *NotificationService) GetUnreadCount(ctx context.Context, userID uint) (int64, error) {
	return s.notificationRepo.GetUnreadCount(ctx, userID)
}

func init() {
	_ = json.Marshal // ensure json is used
}