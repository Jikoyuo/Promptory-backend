//go:build wip
// +build wip

package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"promptory-backend/internal/errors"
	"promptory-backend/internal/models"
	"promptory-backend/internal/repository"
)

// SubscriptionService handles subscription management and billing
type SubscriptionService struct {
	orgRepo     repository.OrganizationRepository
	userRepo    repository.UserRepository
	productRepo repository.ProductRepository
	warehouseRepo repository.WarehouseRepository
	stripeAPIKey string
}

// Plan limits by subscription tier
var SubscriptionLimits = map[string]map[string]int{
	"free":      {"products": 50, "warehouses": 1, "users": 2},
	"starter":   {"products": 500, "warehouses": 3, "users": 10},
	"pro":       {"products": 5000, "warehouses": 10, "users": 50},
	"enterprise": {"products": -1, "warehouses": -1, "users": -1},
}

// PlanPrices represents pricing for each plan
var PlanPrices = map[string]float64{
	"free":      0,
	"starter":   29,
	"pro":       99,
	"enterprise": 299,
}

// NewSubscriptionService creates a new subscription service
func NewSubscriptionService(
	orgRepo repository.OrganizationRepository,
	userRepo repository.UserRepository,
	productRepo repository.ProductRepository,
	warehouseRepo repository.WarehouseRepository,
	stripeAPIKey string,
) *SubscriptionService {
	return &SubscriptionService{
		orgRepo:       orgRepo,
		userRepo:      userRepo,
		productRepo:  productRepo,
		warehouseRepo: warehouseRepo,
		stripeAPIKey:  stripeAPIKey,
	}
}

// CheckPlanLimits checks if organization is within subscription limits
func (s *SubscriptionService) CheckPlanLimits(ctx context.Context, orgID string, resourceType string) error {
	org, err := s.orgRepo.GetByID(ctx, orgID)
	if err != nil {
		return errors.NewNotFoundError("organization")
	}

	limits, ok := SubscriptionLimits[org.SubscriptionPlan]
	if !ok {
		return errors.NewDomainError("INVALID_PLAN", "invalid subscription plan")
	}

	limit, ok := limits[resourceType]
	if !ok {
		return nil // Resource type not limited for this plan
	}

	if limit == -1 {
		return nil // Unlimited
	}

	var currentCount int

	switch resourceType {
	case "products":
		currentCount, err = s.productRepo.CountByOrg(ctx, orgID)
	case "warehouses":
		currentCount, err = s.warehouseRepo.CountByOrg(ctx, orgID)
	case "users":
		currentCount, err = s.userRepo.CountByOrg(ctx, orgID)
	}

	if err != nil {
		return fmt.Errorf("failed to count %s: %w", resourceType, err)
	}

	if currentCount >= limit {
		return errors.NewLimitExceededError(resourceType)
	}

	return nil
}

// CheckAllPlanLimits checks all resource limits for an organization
func (s *SubscriptionService) CheckAllPlanLimits(ctx context.Context, orgID string) (map[string]int, map[string]int, error) {
	org, err := s.orgRepo.GetByID(ctx, orgID)
	if err != nil {
		return nil, nil, errors.NewNotFoundError("organization")
	}

	limits := SubscriptionLimits[org.SubscriptionPlan]

	currentCounts := make(map[string]int)
	productCount, _ := s.productRepo.CountByOrg(ctx, orgID)
	warehouseCount, _ := s.warehouseRepo.CountByOrg(ctx, orgID)
	userCount, _ := s.userRepo.CountByOrg(ctx, orgID)

	currentCounts["products"] = productCount
	currentCounts["warehouses"] = warehouseCount
	currentCounts["users"] = userCount

	return limits, currentCounts, nil
}

// GetPlanInfo returns information about available plans
func (s *SubscriptionService) GetPlanInfo() map[string]PlanInfo {
	plans := make(map[string]PlanInfo)

	for plan, limits := range SubscriptionLimits {
		plans[plan] = PlanInfo{
			Name:     plan,
			Price:    PlanPrices[plan],
			Limits:   limits,
		}
	}

	return plans
}

// CreateStripeSubscription creates a Stripe subscription for an organization
func (s *SubscriptionService) CreateStripeSubscription(ctx context.Context, orgID, plan, paymentMethodID string) error {
	org, err := s.orgRepo.GetByID(ctx, orgID)
	if err != nil {
		return errors.NewNotFoundError("organization")
	}

	if plan == "free" {
		return nil // Free plan doesn't need Stripe subscription
	}

	if s.stripeAPIKey == "" {
		return errors.NewDomainError("STRIPE_NOT_CONFIGURED", "Stripe API key not configured")
	}

	// Stub implementation - would call Stripe API
	subscriptionID, err := s.createStripeSubscriptionStub(ctx, org, plan, paymentMethodID)
	if err != nil {
		return fmt.Errorf("failed to create Stripe subscription: %w", err)
	}

	org.StripeSubID.String = subscriptionID
	org.StripeSubID.Valid = true
	org.SubscriptionPlan = plan

	if err := s.orgRepo.Update(ctx, org); err != nil {
		return fmt.Errorf("failed to update organization: %w", err)
	}

	return nil
}

// HandleWebhook handles Stripe webhook events
func (s *SubscriptionService) HandleWebhook(ctx context.Context, event WebhookEvent) error {
	switch event.Type {
	case "customer.subscription.created":
		return s.handleSubscriptionCreated(ctx, event)
	case "customer.subscription.updated":
		return s.handleSubscriptionUpdated(ctx, event)
	case "customer.subscription.deleted":
		return s.handleSubscriptionDeleted(ctx, event)
	case "invoice.payment_failed":
		return s.handlePaymentFailed(ctx, event)
	case "invoice.payment_succeeded":
		return s.handlePaymentSucceeded(ctx, event)
	default:
		log.Printf("Unhandled webhook event type: %s", event.Type)
		return nil
	}
}

// handleSubscriptionCreated handles new Stripe subscription
func (s *SubscriptionService) handleSubscriptionCreated(ctx context.Context, event WebhookEvent) error {
	subscription := event.Data["subscription"].(map[string]interface{})
	orgID := event.Data["org_id"].(string)

	org, err := s.orgRepo.GetByID(ctx, orgID)
	if err != nil {
		return errors.NewNotFoundError("organization")
	}

	org.StripeSubID.String = subscription["id"].(string)
	org.StripeSubID.Valid = true
	org.SubscriptionPlan = "starter" // Default to starter on Stripe subscription

	return s.orgRepo.Update(ctx, org)
}

// handleSubscriptionUpdated handles subscription update
func (s *SubscriptionService) handleSubscriptionUpdated(ctx context.Context, event WebhookEvent) error {
	subscription := event.Data["subscription"].(map[string]interface{})
	orgID := event.Data["org_id"].(string)

	org, err := s.orgRepo.GetByID(ctx, orgID)
	if err != nil {
		return errors.NewNotFoundError("organization")
	}

	// Extract plan from Stripe price ID
	if priceID, ok := subscription["items"].(map[string]interface{})["data"].([]interface{})[0].(map[string]interface{})["price"].(map[string]interface{})["id"].(string); ok {
		org.SubscriptionPlan = s.mapStripePriceToPlan(priceID)
	}

	return s.orgRepo.Update(ctx, org)
}

// handleSubscriptionDeleted handles subscription cancellation
func (s *SubscriptionService) handleSubscriptionDeleted(ctx context.Context, event WebhookEvent) error {
	orgID := event.Data["org_id"].(string)

	org, err := s.orgRepo.GetByID(ctx, orgID)
	if err != nil {
		return errors.NewNotFoundError("organization")
	}

	org.SubscriptionPlan = "free"
	org.StripeSubID.String = ""
	org.StripeSubID.Valid = false

	return s.orgRepo.Update(ctx, org)
}

// handlePaymentFailed handles failed payment
func (s *SubscriptionService) handlePaymentFailed(ctx context.Context, event WebhookEvent) error {
	// Log the failure and potentially downgrade to free tier
	log.Printf("Payment failed for organization: %s", event.Data["org_id"])
	return nil
}

// handlePaymentSucceeded handles successful payment
func (s *SubscriptionService) handlePaymentSucceeded(ctx context.Context, event WebhookEvent) error {
	log.Printf("Payment succeeded for organization: %s", event.Data["org_id"])
	return nil
}

// mapStripePriceToPlan maps Stripe price ID to plan name
func (s *SubscriptionService) mapStripePriceToPlan(priceID string) string {
	// Stub implementation - would look up from Stripe price IDs
	switch {
	case priceID == "price_starter":
		return "starter"
	case priceID == "price_pro":
		return "pro"
	case priceID == "price_enterprise":
		return "enterprise"
	default:
		return "starter"
	}
}

// createStripeSubscriptionStub creates Stripe subscription (stub with exponential backoff)
func (s *SubscriptionService) createStripeSubscriptionStub(ctx context.Context, org *models.Organization, plan, paymentMethodID string) (string, error) {
	maxRetries := 3
	baseDelay := time.Millisecond * 100

	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			delay := baseDelay * time.Duration(1<<uint(attempt-1))
			time.Sleep(delay)
		}

		// Stub implementation - in production this would make actual Stripe API call
		// stripeSubscription, err := stripeClient.Subscriptions.New(&stripe.SubscriptionParams{
		//     Customer: stripe.String(org.StripeCustomerID.String),
		//     Items: []*stripe.SubscriptionItemsParams{
		//         &stripe.SubscriptionItemsParams{
		//             Price: stripe.String(priceID),
		//         },
		//     },
		//     PaymentBehavior: stripe.String("default_incomplete"),
		// })

		if attempt == maxRetries-1 {
			return "", fmt.Errorf("Stripe API call failed after %d attempts", maxRetries)
		}
	}

	return fmt.Sprintf("sub_%s_%d", org.ID, time.Now().Unix()), nil
}

// UpdateSubscriptionPlan updates organization's subscription plan
func (s *SubscriptionService) UpdateSubscriptionPlan(ctx context.Context, orgID, plan string) error {
	if _, ok := SubscriptionLimits[plan]; !ok {
		return errors.NewDomainError("INVALID_PLAN", "invalid subscription plan")
	}

	org, err := s.orgRepo.GetByID(ctx, orgID)
	if err != nil {
		return errors.NewNotFoundError("organization")
	}

	org.SubscriptionPlan = plan
	org.UpdatedAt = time.Now()

	return s.orgRepo.Update(ctx, org)
}

// CancelSubscription cancels organization's Stripe subscription
func (s *SubscriptionService) CancelSubscription(ctx context.Context, orgID string) error {
	org, err := s.orgRepo.GetByID(ctx, orgID)
	if err != nil {
		return errors.NewNotFoundError("organization")
	}

	if org.StripeSubID.Valid && s.stripeAPIKey != "" {
		// Would call Stripe API to cancel subscription
		log.Printf("Cancelling Stripe subscription: %s", org.StripeSubID.String)
	}

	org.SubscriptionPlan = "free"
	org.StripeSubID.String = ""
	org.StripeSubID.Valid = false
	org.UpdatedAt = time.Now()

	return s.orgRepo.Update(ctx, org)
}

// PlanInfo represents plan information
type PlanInfo struct {
	Name   string `json:"name"`
	Price  float64 `json:"price"`
	Limits map[string]int `json:"limits"`
}

// WebhookEvent represents a Stripe webhook event
type WebhookEvent struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	CreatedAt int64                  `json:"created"`
	Data      map[string]interface{} `json:"data"`
}