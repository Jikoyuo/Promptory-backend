package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"promptory-backend/internal/models"
	"promptory-backend/pkg/response"
)

// TransferFilters for list query params
type TransferFilters struct {
	Status          string `form:"status"`
	FromWarehouseID *uint  `form:"from_warehouse_id"`
	ToWarehouseID   *uint  `form:"to_warehouse_id"`
	Page            int    `form:"page,default=1"`
	PageSize        int    `form:"page_size,default=20"`
}

// RegisterTransferRoutes registers transfer handler routes
func RegisterTransferRoutes(rg *gin.RouterGroup) {
	transfers := rg.Group("/transfers")
	transfers.Use(authRequired())
	{
		transfers.GET("", listTransfers)
		transfers.POST("", createTransfer)
		transfers.GET("/:id", getTransfer)
		transfers.PUT("/:id", updateTransfer)
		transfers.POST("/:id/ship", shipTransfer)
		transfers.POST("/:id/receive", receiveTransfer)
		transfers.POST("/:id/cancel", cancelTransfer)
	}
}

// GET /api/v1/transfers - List stock transfers
func listTransfers(c *gin.Context) {
	var filters TransferFilters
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
		validStatuses := map[models.TransferStatus]bool{
			models.TransferStatusDraft:     true,
			models.TransferStatusInTransit: true,
			models.TransferStatusPartial:  true,
			models.TransferStatusCompleted: true,
			models.TransferStatusCancelled: true,
		}
		if !validStatuses[models.TransferStatus(filters.Status)] {
			response.BadRequest(c, "Invalid status")
			return
		}
	}

	// In production: Query transfers with filters
	transfers := []gin.H{
		{
			"id":                1,
			"status":            models.TransferStatusInTransit,
			"from_warehouse_id": 1,
			"from_warehouse_name": "Main Warehouse",
			"to_warehouse_id":   2,
			"to_warehouse_name": "Secondary Warehouse",
			"item_count":        3,
			"created_by":        1,
			"creator_name":      "John Doe",
			"created_at":        "2026-05-15T10:00:00Z",
		},
	}

	total := int64(1)
	response.SuccessWithPagination(c, transfers, total, filters.Page, filters.PageSize)
}

// CreateTransferRequest for POST /transfers
type CreateTransferRequest struct {
	FromWarehouseID uint                `json:"from_warehouse_id" binding:"required"`
	ToWarehouseID  uint                `json:"to_warehouse_id" binding:"required"`
	Notes          string              `json:"notes"`
	Items          []TransferItemReq   `json:"items" binding:"required,min=1"`
}

// POST /api/v1/transfers - Create stock transfer
func createTransfer(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID
	userID, _ := c.Get(ContextUserID)

	var req CreateTransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// Validate warehouses are different
	if req.FromWarehouseID == req.ToWarehouseID {
		response.BadRequest(c, "Source and destination must be different")
		return
	}

	// Validate items
	for i, item := range req.Items {
		if item.Quantity < 1 {
			response.BadRequest(c, "Item "+strconv.Itoa(i)+": quantity must be at least 1")
			return
		}
	}

	// In production:
	// 1. Verify warehouses belong to org
	// 2. For each item: verify available quantity
	// 3. Create transfer in draft status
	// 4. Create audit log

	transfer := gin.H{
		"id":                1,
		"org_id":            orgID,
		"status":            models.TransferStatusDraft,
		"from_warehouse_id": req.FromWarehouseID,
		"to_warehouse_id":   req.ToWarehouseID,
		"items":             req.Items,
		"notes":             req.Notes,
		"created_by":        userID,
		"created_at":        "2026-05-17T10:00:00Z",
	}

	response.Created(c, transfer)
}

// GET /api/v1/transfers/:id - Get transfer details
func getTransfer(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	// In production: Query transfer with items
	transfer := gin.H{
		"id":                id,
		"status":            models.TransferStatusInTransit,
		"from_warehouse_id": 1,
		"from_warehouse_name": "Main Warehouse",
		"to_warehouse_id":   2,
		"to_warehouse_name": "Secondary Warehouse",
		"notes":             "Transfer stock for Q2",
		"items": []gin.H{
			{
				"id":          1,
				"product_id":  1,
				"product_name": "Sample Product",
				"product_sku": "SKU-001",
				"quantity":    20,
				"received_qty": 0,
			},
		},
		"created_by":  1,
		"creator_name": "John Doe",
		"created_at":  "2026-05-15T10:00:00Z",
	}

	response.Success(c, transfer)
}

// UpdateTransferRequest for PUT /transfers/:id
type UpdateTransferRequest struct {
	Notes *string `json:"notes"`
	Items []TransferItemReq `json:"items"`
}

// PUT /api/v1/transfers/:id - Update transfer (only draft)
func updateTransfer(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req UpdateTransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// In production:
	// 1. Verify transfer exists and is in draft status
	// 2. Update fields
	// 3. Create audit log

	_ = id

	updated := gin.H{
		"id":         id,
		"updated_at": "2026-05-17T10:00:00Z",
		"message":    "Transfer updated successfully",
	}

	response.Success(c, updated)
}

// POST /api/v1/transfers/:id/ship - Mark transfer as shipped
func shipTransfer(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	// In production:
	// 1. Verify transfer exists and is in draft status
	// 2. Update status to in_transit
	// 3. Create StockMovement (type=transfer_out) for each item
	// 4. Reduce available quantity, increase in_transit
	// 5. Create audit log

	_ = id

	response.Success(c, gin.H{
		"id":      id,
		"status":  models.TransferStatusInTransit,
		"shipped_at": "2026-05-17T10:00:00Z",
	})
}

// ReceiveTransferRequest for POST /transfers/:id/receive
type ReceiveTransferRequest struct {
	Items []ReceiveTransferItemReq `json:"items"`
	Notes string                   `json:"notes"`
}

type ReceiveTransferItemReq struct {
	ItemID       uint   `json:"item_id" binding:"required"`
	ReceivedQty  int    `json:"received_qty" binding:"required,min=0"`
	ZoneID       *uint  `json:"zone_id"`
	SerialNumbers []string `json:"serial_numbers"`
}

// POST /api/v1/transfers/:id/receive - Receive transfer items
func receiveTransfer(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	userID, _ := c.Get(ContextUserID)

	var req ReceiveTransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// In production:
	// 1. Verify transfer exists and is in in_transit/partial status
	// 2. For each item: update received_qty
	// 3. Create StockMovement (type=transfer_in) for received items
	// 4. Update inventory quantities at destination
	// 5. Handle partial receive: split transfer if needed (EC-8)
	// 6. Create audit log

	receipt := gin.H{
		"id":            1,
		"transfer_id":   id,
		"received_items": req.Items,
		"received_at":   "2026-05-17T10:00:00Z",
		"received_by":   userID,
	}

	response.Created(c, receipt)
}

// POST /api/v1/transfers/:id/cancel - Cancel transfer
func cancelTransfer(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	reason := c.Query("reason")

	// In production:
	// 1. Verify transfer exists and is not completed/cancelled
	// 2. If in_transit, restore inventory at source
	// 3. Update status to cancelled
	// 4. Create audit log

	_ = id

	response.Success(c, gin.H{
		"id":      id,
		"status":  models.TransferStatusCancelled,
		"reason":  reason,
		"message": "Transfer cancelled successfully",
	})
}