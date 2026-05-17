package handlers

import (
	"github.com/gin-gonic/gin"
	"promptory-backend/internal/models"
	"promptory-backend/pkg/response"
)

// AdjustmentFilters for list query params
type AdjustmentFilters struct {
	Status      string `form:"status"`
	ProductID   *uint  `form:"product_id"`
	WarehouseID *uint  `form:"warehouse_id"`
	Page        int    `form:"page,default=1"`
	PageSize    int    `form:"page_size,default=20"`
}

// RegisterAdjustmentRoutes registers adjustment handler routes
func RegisterAdjustmentRoutes(rg *gin.RouterGroup) {
	adjustments := rg.Group("/adjustments")
	adjustments.Use(authRequired())
	{
		adjustments.GET("", listAdjustments)
		adjustments.POST("", createAdjustment)
		adjustments.GET("/:id", getAdjustment)
		adjustments.POST("/:id/approve", approveAdjustment)
		adjustments.POST("/:id/reject", rejectAdjustment)
	}
}

// GET /api/v1/adjustments - List stock adjustments
func listAdjustments(c *gin.Context) {
	var filters AdjustmentFilters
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

	// Validate status
	if filters.Status != "" {
		validStatuses := map[models.AdjustmentStatus]bool{
			models.AdjustmentStatusPending:  true,
			models.AdjustmentStatusApproved: true,
			models.AdjustmentStatusRejected: true,
		}
		if !validStatuses[models.AdjustmentStatus(filters.Status)] {
			response.BadRequest(c, "Invalid status")
			return
		}
	}

	// In production: Query adjustments with filters
	adjustments := []gin.H{
		{
			"id":            1,
			"status":        models.AdjustmentStatusPending,
			"product_id":    1,
			"product_name": "Sample Product",
			"product_sku":  "SKU-001",
			"warehouse_id": 1,
			"warehouse_name": "Main Warehouse",
			"reason":       "cycle_count",
			"old_quantity": 100,
			"new_quantity": 95,
			"quantity_delta": -5,
			"requested_by": 1,
			"requester_name": "John Doe",
			"notes":        "Physical count discrepancy",
			"created_at":   "2026-05-16T14:00:00Z",
		},
	}

	total := int64(1)
	response.SuccessWithPagination(c, adjustments, total, filters.Page, filters.PageSize)
}

// CreateAdjustmentRequest for POST /adjustments
type CreateAdjustmentRequest struct {
	ProductID   uint   `json:"product_id" binding:"required"`
	WarehouseID uint   `json:"warehouse_id" binding:"required"`
	ZoneID      *uint  `json:"zone_id"`
	NewQuantity int    `json:"new_quantity" binding:"required,min=0"`
	Reason      string `json:"reason" binding:"required,oneof=cycle_count damage theft expiry correction return other"`
	Notes       string `json:"notes"`
}

// POST /api/v1/adjustments - Create stock adjustment (with approval workflow)
func createAdjustment(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID
	userID, _ := c.Get(ContextUserID)
	userRole, _ := c.Get(ContextUserRole)

	var req CreateAdjustmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// In production:
	// 1. Verify product and warehouse belong to org
	// 2. Get current quantity with FOR UPDATE lock
	// 3. Calculate delta
	// 4. Create adjustment record
	// 5. If admin/owner, auto-approve; otherwise require approval
	// 6. If auto-approved, apply adjustment and create movement
	// 7. Create audit log

	// Mock: admin/owner auto-approved
	isAutoApproved := userRole == string(models.RoleOwner) || userRole == string(models.RoleAdmin)

	status := models.AdjustmentStatusPending
	if isAutoApproved {
		status = models.AdjustmentStatusApproved
	}

	adjustment := gin.H{
		"id":             1,
		"org_id":         orgID,
		"product_id":     req.ProductID,
		"warehouse_id":   req.WarehouseID,
		"zone_id":        req.ZoneID,
		"reason":         req.Reason,
		"old_quantity":   100,
		"new_quantity":   req.NewQuantity,
		"quantity_delta": req.NewQuantity - 100,
		"status":         status,
		"requested_by":   userID,
		"notes":          req.Notes,
		"created_at":     "2026-05-17T10:00:00Z",
	}

	response.Created(c, adjustment)
}

// GET /api/v1/adjustments/:id - Get adjustment details
func getAdjustment(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	// In production: Query adjustment with details
	adjustment := gin.H{
		"id":             id,
		"status":         models.AdjustmentStatusPending,
		"product_id":     1,
		"product_name":  "Sample Product",
		"product_sku":   "SKU-001",
		"warehouse_id":   1,
		"warehouse_name": "Main Warehouse",
		"reason":         "cycle_count",
		"old_quantity":   100,
		"new_quantity":   95,
		"quantity_delta": -5,
		"requested_by":   1,
		"requester_name": "John Doe",
		"notes":          "Physical count discrepancy",
		"created_at":     "2026-05-16T14:00:00Z",
	}

	response.Success(c, adjustment)
}

// ApproveAdjustmentRequest for POST /adjustments/:id/approve
type ApproveAdjustmentRequest struct {
	Notes string `json:"notes"`
}

// POST /api/v1/adjustments/:id/approve - Approve adjustment
func approveAdjustment(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	userID, _ := c.Get(ContextUserID)

	var req ApproveAdjustmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// In production:
	// 1. Verify adjustment exists and is pending
	// 2. Verify approver has admin/owner role
	// 3. Get current quantity with FOR UPDATE lock
	// 4. Create StockMovement (type=adjustment)
	// 5. Update inventory quantity
	// 6. Update adjustment status
	// 7. Create audit log

	_ = id

	approved := gin.H{
		"id":           id,
		"status":       models.AdjustmentStatusApproved,
		"reviewed_by":  userID,
		"reviewed_at":  "2026-05-17T10:00:00Z",
		"notes":        req.Notes,
		"message":      "Adjustment approved successfully",
	}

	response.Success(c, approved)
}

// RejectAdjustmentRequest for POST /adjustments/:id/reject
type RejectAdjustmentRequest struct {
	Reason string `json:"reason" binding:"required,min=1"`
	Notes  string `json:"notes"`
}

// POST /api/v1/adjustments/:id/reject - Reject adjustment
func rejectAdjustment(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	userID, _ := c.Get(ContextUserID)

	var req RejectAdjustmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// In production:
	// 1. Verify adjustment exists and is pending
	// 2. Verify approver has admin/owner role
	// 3. Update adjustment status
	// 4. Create audit log

	_ = id

	rejected := gin.H{
		"id":          id,
		"status":      models.AdjustmentStatusRejected,
		"reviewed_by": userID,
		"reviewed_at": "2026-05-17T10:00:00Z",
		"reason":      req.Reason,
		"notes":       req.Notes,
		"message":     "Adjustment rejected",
	}

	response.Success(c, rejected)
}