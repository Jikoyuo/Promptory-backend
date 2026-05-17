package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"promptory-backend/pkg/response"
)

// InventoryFilters for list query params
type InventoryFilters struct {
	WarehouseID *uint  `form:"warehouse_id"`
	ProductID   *uint  `form:"product_id"`
	Category    string `form:"category"`
	BelowPoint  *bool  `form:"below_point"`
	Page        int    `form:"page,default=1"`
	PageSize    int    `form:"page_size,default=50"`
	SortBy      string `form:"sort_by,default=product_name"`
	SortOrder   string `form:"sort_order,default=asc"`
}

// RegisterInventoryRoutes registers inventory handler routes
func RegisterInventoryRoutes(rg *gin.RouterGroup) {
	inventory := rg.Group("/inventory")
	inventory.Use(authRequired())
	{
		inventory.GET("", listInventory)
		inventory.POST("/adjust", adjustInventory)
		inventory.POST("/transfer", transferInventory)
		inventory.GET("/movements", listMovements)
		inventory.GET("/low-stock", listLowStock)
		inventory.GET("/overstock", listOverstock)
	}
}

// GET /api/v1/inventory - List all stock levels
func listInventory(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID

	var filters InventoryFilters
	if err := c.ShouldBindQuery(&filters); err != nil {
		response.BadRequest(c, "Invalid query parameters: "+err.Error())
		return
	}

	// Validate pagination
	if filters.Page < 1 {
		filters.Page = 1
	}
	if filters.PageSize < 1 || filters.PageSize > 100 {
		filters.PageSize = 50
	}

	// In production: Query inventory with org filter and joins
	inventory := []gin.H{
		{
			"id":              1,
			"product_id":       1,
			"product_name":    "Sample Product",
			"product_sku":     "SKU-001",
			"warehouse_id":     1,
			"warehouse_name":  "Main Warehouse",
			"quantity_on_hand": 100,
			"reserved":         5,
			"in_transit":       0,
			"damaged":          2,
			"available":        95, // quantity_on_hand - reserved - damaged
		},
	}

	total := int64(1)

	response.SuccessWithPagination(c, inventory, total, filters.Page, filters.PageSize)
}

// AdjustInventoryRequest for POST /inventory/adjust
type AdjustInventoryRequest struct {
	ProductID   uint   `json:"product_id" binding:"required"`
	WarehouseID uint   `json:"warehouse_id" binding:"required"`
	ZoneID      *uint  `json:"zone_id"`
	NewQuantity int    `json:"new_quantity" binding:"required,min=0"`
	Reason      string `json:"reason" binding:"required,min=1"`
	Notes       string `json:"notes"`
}

// POST /api/v1/inventory/adjust - Create stock adjustment
func adjustInventory(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID
	userID, _ := c.Get(ContextUserID)

	var req AdjustInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// Validate reason
	validReasons := map[string]bool{
		"cycle_count":   true,
		"damage":        true,
		"theft":         true,
		"expiry":        true,
		"correction":    true,
		"return":        true,
		"other":         true,
	}
	if !validReasons[req.Reason] {
		response.BadRequest(c, "Invalid adjustment reason")
		return
	}

	// In production:
	// 1. Verify product and warehouse exist and belong to org
	// 2. Get current quantity (with FOR UPDATE lock for concurrency)
	// 3. Create StockAdjustment record with status=pending
	// 4. If user is admin/owner, auto-approve; otherwise require approval
	// 5. If approved, create StockMovement and update inventory
	// 6. Create audit log

	// Mock response
	adjustment := gin.H{
		"id":             1,
		"org_id":         orgID,
		"product_id":     req.ProductID,
		"warehouse_id":   req.WarehouseID,
		"zone_id":        req.ZoneID,
		"reason":         req.Reason,
		"new_quantity":   req.NewQuantity,
		"quantity_delta": req.NewQuantity - 100, // mock delta
		"status":         "pending",
		"requested_by":   userID,
		"notes":          req.Notes,
		"created_at":     "2026-05-17T10:00:00Z",
	}

	response.Created(c, adjustment)
}

// TransferInventoryRequest for POST /inventory/transfer
type TransferInventoryRequest struct {
	FromWarehouseID uint             `json:"from_warehouse_id" binding:"required"`
	ToWarehouseID   uint             `json:"to_warehouse_id" binding:"required"`
	Items           []TransferItemReq `json:"items" binding:"required,min=1"`
	Notes           string           `json:"notes"`
}

type TransferItemReq struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,min=1"`
}

// POST /api/v1/inventory/transfer - Create stock transfer
func transferInventory(c *gin.Context) {
	userID, _ := c.Get(ContextUserID)

	var req TransferInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// Validate warehouses are different
	if req.FromWarehouseID == req.ToWarehouseID {
		response.BadRequest(c, "Source and destination warehouses must be different")
		return
	}

	// Validate at least one item
	if len(req.Items) == 0 {
		response.BadRequest(c, "At least one transfer item is required")
		return
	}

	// Validate quantities
	for i, item := range req.Items {
		if item.Quantity < 1 {
			response.BadRequest(c, "Item "+strconv.Itoa(i)+": quantity must be at least 1")
			return
		}
	}

	// In production:
	// 1. Verify warehouses exist and belong to org
	// 2. For each item: check available quantity (with FOR UPDATE)
	// 3. Create StockTransfer record
	// 4. Reserve stock in source warehouse
	// 5. Create StockMovement records (type=transfer_out)
	// 6. Create audit log

	transfer := gin.H{
		"id":                1,
		"from_warehouse_id":  req.FromWarehouseID,
		"to_warehouse_id":    req.ToWarehouseID,
		"status":            "draft",
		"items":             req.Items,
		"notes":             req.Notes,
		"created_by":        userID,
		"created_at":        "2026-05-17T10:00:00Z",
	}

	response.Created(c, transfer)
}

// MovementFilters for movement list query params
type MovementFilters struct {
	ProductID   *uint  `form:"product_id"`
	WarehouseID *uint  `form:"warehouse_id"`
	Type        string `form:"type"`
	ReferenceType string `form:"reference_type"`
	StartDate   string `form:"start_date"`
	EndDate     string `form:"end_date"`
	Page        int    `form:"page,default=1"`
	PageSize    int    `form:"page_size,default=50"`
}

// GET /api/v1/inventory/movements - List stock movements
func listMovements(c *gin.Context) {
	var filters MovementFilters
	if err := c.ShouldBindQuery(&filters); err != nil {
		response.BadRequest(c, "Invalid query parameters: "+err.Error())
		return
	}

	// Validate pagination
	if filters.Page < 1 {
		filters.Page = 1
	}
	if filters.PageSize < 1 || filters.PageSize > 100 {
		filters.PageSize = 50
	}

	// Validate movement type
	validTypes := map[string]bool{
		"in":           true,
		"out":          true,
		"transfer_out": true,
		"transfer_in":  true,
		"adjustment":   true,
		"reserved":     true,
		"unreserved":   true,
	}
	if filters.Type != "" && !validTypes[filters.Type] {
		response.BadRequest(c, "Invalid movement type")
		return
	}

	// In production: Query stock_movements with filters
	movements := []gin.H{
		{
			"id":             1,
			"product_id":     1,
			"product_name":   "Sample Product",
			"warehouse_id":   1,
			"warehouse_name": "Main Warehouse",
			"type":           "in",
			"quantity":       50,
			"reference_type": "purchase_order",
			"reference_id":   1,
			"notes":          "PO #12345 received",
			"user_id":        1,
			"user_name":      "John Doe",
			"created_at":     "2026-05-15T10:00:00Z",
		},
	}

	total := int64(1)
	response.SuccessWithPagination(c, movements, total, filters.Page, filters.PageSize)
}

// GET /api/v1/inventory/low-stock - List products below reorder point
func listLowStock(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID
	warehouseID := c.Query("warehouse_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 50
	}

	// In production: Query products where quantity_on_hand < reorder_point
	lowStock := []gin.H{
		{
			"product_id":        1,
			"product_name":     "Sample Product",
			"product_sku":      "SKU-001",
			"warehouse_id":      1,
			"warehouse_name":   "Main Warehouse",
			"quantity_on_hand":  5,
			"reorder_point":     10,
			"reorder_quantity":  20,
			"shortage":          5,
		},
	}

	// Filter by warehouse if specified
	if warehouseID != "" {
		_ = warehouseID
	}

	// Count alerts by org
	total := int64(1)

	response.SuccessWithPagination(c, lowStock, total, page, pageSize)
}

// GET /api/v1/inventory/overstock - List products above threshold
func listOverstock(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID
	warehouseID := c.Query("warehouse_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	threshold := c.DefaultQuery("threshold", "100")
	_ = threshold

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 50
	}

	// In production: Query products where quantity_on_hand > configured threshold
	overstock := []gin.H{
		{
			"product_id":        2,
			"product_name":     "Excess Product",
			"product_sku":      "SKU-002",
			"warehouse_id":      1,
			"warehouse_name":   "Main Warehouse",
			"quantity_on_hand": 500,
			"reorder_point":     10,
			"excess":           490,
		},
	}

	if warehouseID != "" {
		_ = warehouseID
	}

	total := int64(1)

	response.SuccessWithPagination(c, overstock, total, page, pageSize)
}