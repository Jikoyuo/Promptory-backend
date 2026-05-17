package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"promptory-backend/internal/models"
	"promptory-backend/pkg/response"
)

// PurchaseOrderFilters for list query params
type PurchaseOrderFilters struct {
	Status      string `form:"status"`
	SupplierID  *uint  `form:"supplier_id"`
	WarehouseID *uint  `form:"warehouse_id"`
	StartDate   string `form:"start_date"`
	EndDate     string `form:"end_date"`
	Page        int    `form:"page,default=1"`
	PageSize    int    `form:"page_size,default=20"`
}

// RegisterPurchaseOrderRoutes registers purchase order handler routes
func RegisterPurchaseOrderRoutes(rg *gin.RouterGroup) {
	po := rg.Group("/purchase-orders")
	po.Use(authRequired())
	{
		po.GET("", listPurchaseOrders)
		po.POST("", createPurchaseOrder)
		po.GET("/:id", getPurchaseOrder)
		po.PUT("/:id", updatePurchaseOrder)
		po.POST("/:id/receive", receivePurchaseOrder)
		po.POST("/:id/cancel", cancelPurchaseOrder)
	}
}

// GET /api/v1/purchase-orders - List purchase orders
func listPurchaseOrders(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID

	var filters PurchaseOrderFilters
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
		validStatuses := map[models.POStatus]bool{
			models.POStatusDraft:     true,
			models.POStatusSent:      true,
			models.POStatusPartial:  true,
			models.POStatusReceived:  true,
			models.POStatusCancelled: true,
		}
		if !validStatuses[models.POStatus(filters.Status)] {
			response.BadRequest(c, "Invalid status")
			return
		}
	}

	// In production: Query purchase_orders with filters
	orders := []gin.H{
		{
			"id":            1,
			"status":        models.POStatusSent,
			"supplier_id":   1,
			"supplier_name": "Acme Corp",
			"warehouse_id":   1,
			"warehouse_name": "Main Warehouse",
			"order_date":    "2026-05-01T10:00:00Z",
			"expected_date": "2026-05-15T10:00:00Z",
			"total_amount":  1000.00,
			"item_count":    5,
			"created_by":    1,
			"creator_name":  "John Doe",
		},
	}

	total := int64(1)
	response.SuccessWithPagination(c, orders, total, filters.Page, filters.PageSize)
}

// CreatePurchaseOrderRequest for POST /purchase-orders
type CreatePurchaseOrderRequest struct {
	SupplierID   uint                   `json:"supplier_id" binding:"required"`
	WarehouseID  uint                   `json:"warehouse_id" binding:"required"`
	OrderDate    string                 `json:"order_date" binding:"required"`
	ExpectedDate string                 `json:"expected_date"`
	Notes        string                 `json:"notes"`
	Items        []CreatePOItemRequest  `json:"items" binding:"required,min=1"`
}

type CreatePOItemRequest struct {
	ProductID uint    `json:"product_id" binding:"required"`
	Quantity  int     `json:"quantity" binding:"required,min=1"`
	UnitCost  float64 `json:"unit_cost" binding:"required,min=0"`
}

// POST /api/v1/purchase-orders - Create purchase order
func createPurchaseOrder(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID
	userID, _ := c.Get(ContextUserID)

	var req CreatePurchaseOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// Validate items
	for i, item := range req.Items {
		if item.Quantity < 1 {
			response.BadRequest(c, "Item "+strconv.Itoa(i)+" quantity must be at least 1")
			return
		}
		if item.UnitCost < 0 {
			response.BadRequest(c, "Item "+strconv.Itoa(i)+" unit cost cannot be negative")
			return
		}
	}

	// Calculate total
	var total float64
	for _, item := range req.Items {
		total += float64(item.Quantity) * item.UnitCost
	}

	// In production:
	// 1. Verify supplier and warehouse belong to org
	// 2. Verify products exist in org catalog
	// 3. Create PO in draft status
	// 4. Create PO items
	// 5. Create audit log

	po := gin.H{
		"id":           1,
		"org_id":       orgID,
		"status":       models.POStatusDraft,
		"supplier_id":  req.SupplierID,
		"warehouse_id": req.WarehouseID,
		"order_date":   req.OrderDate,
		"expected_date": req.ExpectedDate,
		"notes":        req.Notes,
		"total_amount": total,
		"items":        req.Items,
		"created_by":    userID,
		"created_at":   "2026-05-17T10:00:00Z",
	}

	response.Created(c, po)
}

// GET /api/v1/purchase-orders/:id - Get PO details
func getPurchaseOrder(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	// In production: Query PO with items, supplier, warehouse
	po := gin.H{
		"id":            id,
		"status":        models.POStatusSent,
		"supplier_id":   1,
		"supplier_name": "Acme Corp",
		"warehouse_id":  1,
		"warehouse_name": "Main Warehouse",
		"order_date":   "2026-05-01T10:00:00Z",
		"expected_date": "2026-05-15T10:00:00Z",
		"total_amount": 1000.00,
		"notes":        "Urgent order",
		"created_by":    1,
		"creator_name": "John Doe",
		"items": []gin.H{
			{
				"id":           1,
				"product_id":   1,
				"product_name": "Sample Product",
				"product_sku":  "SKU-001",
				"quantity":     50,
				"received_qty": 0,
				"unit_cost":    20.00,
			},
		},
		"created_at": "2026-01-15T10:00:00Z",
		"updated_at": "2026-05-10T12:00:00Z",
	}

	response.Success(c, po)
}

// UpdatePurchaseOrderRequest for PUT /purchase-orders/:id
type UpdatePurchaseOrderRequest struct {
	SupplierID   *uint                   `json:"supplier_id"`
	WarehouseID  *uint                   `json:"warehouse_id"`
	OrderDate    *string                 `json:"order_date"`
	ExpectedDate *string                 `json:"expected_date"`
	Notes        *string                 `json:"notes"`
	Items        []CreatePOItemRequest   `json:"items"`
	Status       *string                  `json:"status"`
}

// PUT /api/v1/purchase-orders/:id - Update PO
func updatePurchaseOrder(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req UpdatePurchaseOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// In production:
	// 1. Verify PO exists and is in draft/sent status
	// 2. Update fields if allowed
	// 3. If status transition invalid, return error
	// 4. Create audit log

	_ = id

	updated := gin.H{
		"id":         id,
		"updated_at": "2026-05-17T10:00:00Z",
		"message":    "Purchase order updated successfully",
	}

	response.Success(c, updated)
}

// ReceivePurchaseOrderRequest for POST /purchase-orders/:id/receive
type ReceivePurchaseOrderRequest struct {
	Items []ReceiveItemRequest `json:"items" binding:"required,min=1"`
	Notes string               `json:"notes"`
}

type ReceiveItemRequest struct {
	ItemID       uint `json:"item_id" binding:"required"`
	ReceivedQty int  `json:"received_qty" binding:"required,min=0"`
	ZoneID       *uint `json:"zone_id"`
	SerialNumbers []string `json:"serial_numbers"` // for serialized products
}

// POST /api/v1/purchase-orders/:id/receive - Receive goods
func receivePurchaseOrder(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	userID, _ := c.Get(ContextUserID)

	var req ReceivePurchaseOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// Validate received quantities
	for _, item := range req.Items {
		if item.ReceivedQty < 0 {
			response.BadRequest(c, "Received quantity cannot be negative")
			return
		}
	}

	// In production:
	// 1. Verify PO exists and is in sent/partial status
	// 2. For each item: update received_qty
	// 3. Create StockMovement (type=in) for each product
	// 4. Update inventory quantities atomically
	// 5. For serialized products, create serial_number records
	// 6. Check bundle components for auto-deduct (FR-7)
	// 7. Update PO status based on received quantities
	// 8. Create audit log
	// 9. Publish low-stock alerts to Redis if below reorder_point

	receipt := gin.H{
		"id":              1,
		"purchase_order_id": id,
		"received_items":  req.Items,
		"received_date":   "2026-05-17T10:00:00Z",
		"received_by":     userID,
		"notes":           req.Notes,
	}

	response.Created(c, receipt)
}

// POST /api/v1/purchase-orders/:id/cancel - Cancel PO
func cancelPurchaseOrder(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	reason := c.Query("reason")

	// In production:
	// 1. Verify PO exists and is in draft/sent status (not already received)
	// 2. Update status to cancelled
	// 3. Release any reserved inventory
	// 4. Create audit log

	_ = id

	response.Success(c, gin.H{
		"id":      id,
		"status":  models.POStatusCancelled,
		"reason":  reason,
		"message": "Purchase order cancelled successfully",
	})
}