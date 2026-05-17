package handlers

import (
	"encoding/json"
	"fmt"

	"github.com/gin-gonic/gin"
	"promptory-backend/pkg/response"
)

// Stripe webhook events
type StripeWebhookPayload struct {
	ID      string                 `json:"id"`
	Type    string                 `json:"type"`
	Created int64                  `json:"created"`
	Data    StripeWebhookData       `json:"data"`
}

type StripeWebhookData struct {
	Object map[string]interface{} `json:"object"`
}

// RegisterWebhookRoutes registers webhook handler routes
func RegisterWebhookRoutes(rg *gin.RouterGroup) {
	webhooks := rg.Group("/webhooks")
	{
		webhooks.POST("/stripe", handleStripeWebhook)
	}
}

// POST /api/v1/webhooks/stripe - Handle Stripe webhook
func handleStripeWebhook(c *gin.Context) {
	// Get raw body for signature verification
	payload, err := c.GetRawData()
	if err != nil {
		response.BadRequest(c, "Failed to read payload")
		return
	}

	signature := c.GetHeader("Stripe-Signature")
	if signature == "" {
		response.BadRequest(c, "Missing Stripe-Signature header")
		return
	}

	// In production:
	// 1. Verify webhook signature using Stripe SDK
	// 2. Parse event type
	// 3. Handle based on event type:
	//    - customer.subscription.created/updated/deleted
	//    - invoice.paid/incomplete/failed
	//    - payment_intent.succeeded/failed
	// 4. Update org subscription status accordingly
	// 5. Create audit log

	var event StripeWebhookPayload
	if err := json.Unmarshal(payload, &event); err != nil {
		response.BadRequest(c, "Invalid JSON payload")
		return
	}

	// Process based on event type
	switch event.Type {
	case "customer.subscription.created":
		// Handle new subscription
		_ = handleSubscriptionCreated(event.Data.Object)
	case "customer.subscription.updated":
		// Handle subscription changes
		_ = handleSubscriptionUpdated(event.Data.Object)
	case "customer.subscription.deleted":
		// Handle subscription cancellation - downgrade to free
		_ = handleSubscriptionDeleted(event.Data.Object)
	case "invoice.paid":
		// Handle successful payment
		_ = handleInvoicePaid(event.Data.Object)
	case "invoice.payment_failed":
		// Handle failed payment
		_ = handleInvoiceFailed(event.Data.Object)
	default:
		// Unknown event type - log and ignore
		_ = event.Type
	}

	response.Success(c, gin.H{
		"received": true,
		"event_id": event.ID,
	})
}

// Subscription created handler
func handleSubscriptionCreated(data map[string]interface{}) error {
	// Extract customer ID and plan
	customerID, ok := data["customer"].(string)
	if !ok {
		return fmt.Errorf("missing customer ID")
	}

	// In production:
	// 1. Find org by Stripe customer ID
	// 2. Update subscription plan
	// 3. Update plan limits

	_ = customerID
	return nil
}

// Subscription updated handler
func handleSubscriptionUpdated(data map[string]interface{}) error {
	customerID, ok := data["customer"].(string)
	if !ok {
		return fmt.Errorf("missing customer ID")
	}

	// In production:
	// 1. Update subscription status
	// 2. Adjust plan limits

	_ = customerID
	return nil
}

// Subscription deleted handler
func handleSubscriptionDeleted(data map[string]interface{}) error {
	customerID, ok := data["customer"].(string)
	if !ok {
		return fmt.Errorf("missing customer ID")
	}

	// In production:
	// 1. Downgrade org to free plan
	// 2. Enforce free tier limits

	_ = customerID
	return nil
}

// Invoice paid handler
func handleInvoicePaid(data map[string]interface{}) error {
	// In production: Log successful payment
	return nil
}

// Invoice failed handler
func handleInvoiceFailed(data map[string]interface{}) error {
	customerID, ok := data["customer"].(string)
	if !ok {
		return fmt.Errorf("missing customer ID")
	}

	// In production:
	// 1. Send payment failure notification
	// 2. Log for retry

	_ = customerID
	return nil
}