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

// AlertService handles alert rules and notifications
type AlertService struct {
	alertRepo        *repository.AlertRuleRepository
	notificationRepo *repository.NotificationRepository
	inventoryRepo    *repository.InventoryRepository
	redisClient      RedisClient
}

// AlertPayload represents the message sent to Redis pub/sub
type AlertPayload struct {
	Type        string                 `json:"type"`
	OrgID       uint                    `json:"org_id"`
	ProductID   uint                    `json:"product_id"`
	WarehouseID uint                    `json:"warehouse_id"`
	Threshold   int                     `json:"threshold"`
	CurrentQty  int                     `json:"current_qty"`
	AlertType   string                  `json:"alert_type"`
	Message     string                  `json:"message"`
	Data        map[string]interface{}  `json:"data"`
	Timestamp   time.Time               `json:"timestamp"`
}

// NewAlertService creates a new alert service
func NewAlertService(
	alertRepo *repository.AlertRuleRepository,
	notificationRepo *repository.NotificationRepository,
	inventoryRepo *repository.InventoryRepository,
	redisClient RedisClient,
) *AlertService {
	return &AlertService{
		alertRepo:        alertRepo,
		notificationRepo: notificationRepo,
		inventoryRepo:    inventoryRepo,
		redisClient:      redisClient,
	}
}

// CheckAlertRules checks and triggers alerts based on stock levels
func (s *AlertService) CheckAlertRules(ctx context.Context, orgID, productID, warehouseID uint) {
	rules, err := s.alertRepo.GetActiveRulesByProduct(ctx, orgID, productID)
	if err != nil {
		log.Printf("Failed to get alert rules: %v", err)
		return
	}

	inv, err := s.inventoryRepo.GetByProductAndWarehouse(ctx, orgID, productID, warehouseID)
	if err != nil {
		log.Printf("Failed to get inventory for alert check: %v", err)
		return
	}

	for _, rule := range rules {
		if !rule.IsActive {
			continue
		}

		if rule.WarehouseID != nil && *rule.WarehouseID != warehouseID && *rule.WarehouseID != 0 {
			continue
		}

		triggered := s.evaluateThreshold(rule.AlertType, int(inv.QuantityOnHand), int(rule.Threshold))
		if triggered {
			s.publishAlert(ctx, orgID, productID, warehouseID, rule, int(inv.QuantityOnHand))
		}
	}
}

// evaluateThreshold checks if an alert should be triggered
func (s *AlertService) evaluateThreshold(alertType string, currentQty, threshold int) bool {
	switch alertType {
	case "low_stock":
		return currentQty <= threshold
	case "over_stock":
		return currentQty >= threshold
	case "reorder_point":
		return currentQty <= threshold
	default:
		return false
	}
}

// publishAlert publishes alert to Redis pub/sub and creates notification
func (s *AlertService) publishAlert(ctx context.Context, orgID, productID, warehouseID uint, rule *models.AlertRule, currentQty int) {
	alertType := s.getAlertTypeLabel(rule.AlertType)
	message := fmt.Sprintf(
		"%s alert: Product %d (Warehouse: %d) has %d units (threshold: %d)",
		alertType, productID, warehouseID, currentQty, rule.Threshold,
	)

	payload := AlertPayload{
		Type:        "alert",
		OrgID:       orgID,
		ProductID:   productID,
		WarehouseID: warehouseID,
		Threshold:   int(rule.Threshold),
		CurrentQty:  currentQty,
		AlertType:   rule.AlertType,
		Message:     message,
		Data: map[string]interface{}{
			"rule_id":    rule.ID,
			"alert_type": rule.AlertType,
		},
		Timestamp: time.Now(),
	}

	channel := fmt.Sprintf("alerts:%d", orgID)
	if s.redisClient != nil {
		if err := s.redisClient.Publish(ctx, channel, payload); err != nil {
			log.Printf("Failed to publish alert to Redis: %v", err)
		}
	}

	s.createNotification(ctx, orgID, productID, warehouseID, message, rule.AlertType, rule.ID)
}

// createNotification creates an in-app notification record
func (s *AlertService) createNotification(ctx context.Context, orgID, productID, warehouseID uint, message, alertType string, ruleID uint) {
	notification := &models.Notification{
		OrgID:      orgID,
		Type:       alertType,
		Title:      s.getAlertTypeLabel(alertType),
		Message:    message,
		EntityType: "alert",
		EntityID:   &ruleID,
	}

	if err := s.notificationRepo.Create(ctx, notification); err != nil {
		log.Printf("Failed to create notification: %v", err)
	}
}

// getAlertTypeLabel returns human-readable alert type label
func (s *AlertService) getAlertTypeLabel(alertType string) string {
	switch alertType {
	case "low_stock":
		return "Low Stock"
	case "over_stock":
		return "Over Stock"
	case "reorder_point":
		return "Reorder Point"
	default:
		return "Stock Alert"
	}
}

// GetActiveAlerts returns all active alerts for an organization
func (s *AlertService) GetActiveAlerts(ctx context.Context, orgID uint) ([]models.AlertRule, error) {
	return s.alertRepo.GetAllActive(ctx, orgID)
}

// CreateAlertRule creates a new alert rule
func (s *AlertService) CreateAlertRule(ctx context.Context, rule *models.AlertRule) error {
	return s.alertRepo.Create(ctx, rule)
}

// UpdateAlertRule updates an existing alert rule
func (s *AlertService) UpdateAlertRule(ctx context.Context, rule *models.AlertRule) error {
	return s.alertRepo.Update(ctx, rule)
}

// ToggleAlertRule activates or deactivates an alert rule
func (s *AlertService) ToggleAlertRule(ctx context.Context, orgID, ruleID uint, active bool) error {
	return s.alertRepo.ToggleActive(ctx, orgID, ruleID, active)
}

// TriggerManualAlert triggers an alert manually (for testing/admin purposes)
func (s *AlertService) TriggerManualAlert(ctx context.Context, orgID, productID, warehouseID uint, alertType string, threshold, currentQty int) error {
	rule := &models.AlertRule{
		ID:          0,
		OrgID:       orgID,
		ProductID:   &productID,
		WarehouseID: &warehouseID,
		AlertType:   alertType,
		Threshold:   int64(threshold),
		IsActive:    true,
	}

	s.publishAlert(ctx, orgID, productID, warehouseID, rule, currentQty)
	return nil
}

func mustMarshal(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}