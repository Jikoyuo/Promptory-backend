package handlers

import (
	"time"

	"github.com/gin-gonic/gin"
	"promptory-backend/internal/models"
	"promptory-backend/pkg/response"
)

// IntegrationFilters for list query params
type IntegrationFilters struct {
	Platform string `form:"platform"`
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=20"`
}

// RegisterIntegrationRoutes registers integration handler routes
func RegisterIntegrationRoutes(rg *gin.RouterGroup) {
	integrations := rg.Group("/integrations")
	integrations.Use(authRequired())
	{
		integrations.GET("", listIntegrations)
		integrations.POST("/:platform/connect", connectIntegration)
		integrations.POST("/:platform/sync", syncIntegration)
		integrations.DELETE("/:platform", disconnectIntegration)
	}
}

// GET /api/v1/integrations - List all integrations
func listIntegrations(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID

	var filters IntegrationFilters
	if err := c.ShouldBindQuery(&filters); err != nil {
		response.BadRequest(c, "Invalid query parameters: "+err.Error())
		return
	}

	if filters.Page < 1 {
		filters.Page = 1
	}
	if filters.PageSize < 1 || filters.PageSize > 100 {
		filters.PageSize = 20
	}

	// In production: Query integrations for org
	integrations := []gin.H{
		{
			"id":           1,
			"platform":     models.PlatformShopify,
			"is_connected": true,
			"last_sync_at": "2026-05-17T09:00:00Z",
			"sync_status":  "success",
			"product_count": 150,
		},
		{
			"id":           2,
			"platform":     models.PlatformTokopedia,
			"is_connected": false,
			"last_sync_at": nil,
			"sync_status":  nil,
			"product_count": 0,
		},
		{
			"id":           3,
			"platform":     models.PlatformLazada,
			"is_connected": false,
			"last_sync_at": nil,
			"sync_status":  nil,
			"product_count": 0,
		},
	}

	total := int64(3)
	response.SuccessWithPagination(c, integrations, total, filters.Page, filters.PageSize)
}

// ConnectIntegrationRequest for POST /integrations/:platform/connect
type ConnectIntegrationRequest struct {
	APIKey     string `json:"api_key"`
	APISecret  string `json:"api_secret"`
	ShopURL    string `json:"shop_url"`    // for Shopify
	AccessToken string `json:"access_token"` // for Tokopedia/Lazada
	ShopID     string `json:"shop_id"`     // for Tokopedia
}

// POST /api/v1/integrations/:platform/connect - Connect platform
func connectIntegration(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID
	platform := c.Param("platform")

	// Validate platform
	validPlatforms := map[models.IntegrationPlatform]bool{
		models.PlatformShopify:   true,
		models.PlatformTokopedia: true,
		models.PlatformLazada:    true,
	}
	if !validPlatforms[models.IntegrationPlatform(platform)] {
		response.BadRequest(c, "Invalid platform: "+platform)
		return
	}

	var req ConnectIntegrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// In production:
	// 1. Validate credentials with platform API
	// 2. Store encrypted credentials
	// 3. Create/update integration record
	// 4. Create audit log

	integration := gin.H{
		"id":            1,
		"org_id":        orgID,
		"platform":      platform,
		"is_connected":  true,
		"connected_at":  time.Now().Format(time.RFC3339),
		"message":       "Successfully connected to " + platform,
	}

	response.Created(c, integration)
}

// SyncIntegrationRequest for POST /integrations/:platform/sync
type SyncIntegrationRequest struct {
	Direction   string `json:"direction" binding:"oneof=import export bidirectional"`
	ProductIDs []uint `json:"product_ids"` // specific products to sync, empty = all
}

// POST /api/v1/integrations/:platform/sync - Sync inventory with platform
func syncIntegration(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID
	userID, _ := c.Get(ContextUserID)
	platform := c.Param("platform")

	// Validate platform
	validPlatforms := map[models.IntegrationPlatform]bool{
		models.PlatformShopify:   true,
		models.PlatformTokopedia: true,
		models.PlatformLazada:    true,
	}
	if !validPlatforms[models.IntegrationPlatform(platform)] {
		response.BadRequest(c, "Invalid platform: "+platform)
		return
	}

	var req SyncIntegrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// Default direction
	if req.Direction == "" {
		req.Direction = "bidirectional"
	}

	// In production:
	// 1. Verify integration is connected
	// 2. Fetch inventory from platform (for import direction)
	// 3. Push inventory updates to platform (for export direction)
	// 4. Handle API rate limiting with retry
	// 5. Create audit log with sync results
	// 6. Return detailed results

	// Mock response
	syncResult := gin.H{
		"id":           1,
		"platform":     platform,
		"direction":    req.Direction,
		"status":       "in_progress",
		"started_at":   time.Now().Format(time.RFC3339),
		"product_ids":   req.ProductIDs,
	}

	// For demo, show immediate completion
	syncResult["status"] = "completed"
	syncResult["completed_at"] = time.Now().Format(time.RFC3339)
	syncResult["imported"] = 50
	syncResult["exported"] = 100
	syncResult["failed"] = 2
	syncResult["errors"] = []gin.H{
		{"product_id": 1, "error": "SKU not found in platform"},
		{"product_id": 2, "error": "Invalid price format"},
	}

	_ = orgID
	_ = userID

	response.Created(c, syncResult)
}

// DELETE /api/v1/integrations/:platform - Disconnect platform
func disconnectIntegration(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID
	platform := c.Param("platform")

	// Validate platform
	validPlatforms := map[models.IntegrationPlatform]bool{
		models.PlatformShopify:   true,
		models.PlatformTokopedia: true,
		models.PlatformLazada:    true,
	}
	if !validPlatforms[models.IntegrationPlatform(platform)] {
		response.BadRequest(c, "Invalid platform: "+platform)
		return
	}

	// In production:
	// 1. Delete/revoke integration credentials
	// 2. Update integration record
	// 3. Create audit log

	_ = orgID

	response.Success(c, gin.H{
		"platform":   platform,
		"disconnected": true,
		"message":    "Successfully disconnected from " + platform,
	})
}