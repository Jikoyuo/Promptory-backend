package handlers

import (
	"github.com/gin-gonic/gin"
	"promptory-backend/pkg/response"
)

// WarehouseFilters for list query params
type WarehouseFilters struct {
	IsActive bool `form:"is_active"`
	Page     int  `form:"page,default=1"`
	PageSize int  `form:"page_size,default=50"`
}

// RegisterWarehouseRoutes registers warehouse handler routes
func RegisterWarehouseRoutes(rg *gin.RouterGroup) {
	warehouses := rg.Group("/warehouses")
	warehouses.Use(authRequired())
	{
		warehouses.GET("", listWarehouses)
		warehouses.POST("", createWarehouse)
		warehouses.GET("/:id", getWarehouse)
		warehouses.PUT("/:id", updateWarehouse)
		warehouses.GET("/:id/zones", listWarehouseZones)
		warehouses.POST("/:id/zones", createWarehouseZone)
	}
}

// GET /api/v1/warehouses - List warehouses
func listWarehouses(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID

	var filters WarehouseFilters
	if err := c.ShouldBindQuery(&filters); err != nil {
		response.BadRequest(c, "Invalid query parameters: "+err.Error())
		return
	}

	if filters.Page < 1 {
		filters.Page = 1
	}
	if filters.PageSize < 1 || filters.PageSize > 100 {
		filters.PageSize = 50
	}

	// In production: Query warehouses filtered by org_id
	warehouses := []gin.H{
		{
			"id":       1,
			"name":     "Main Warehouse",
			"address":  "123 Main St, City",
			"is_active": true,
			"zone_count": 5,
		},
		{
			"id":       2,
			"name":     "Secondary Warehouse",
			"address":  "456 Oak Ave, Town",
			"is_active": true,
			"zone_count": 3,
		},
	}

	total := int64(2)

	response.SuccessWithPagination(c, warehouses, total, filters.Page, filters.PageSize)
}

// CreateWarehouseRequest for POST /warehouses
type CreateWarehouseRequest struct {
	Name    string `json:"name" binding:"required,min=1,max=255"`
	Address string `json:"address" binding:"max=500"`
}

// POST /api/v1/warehouses - Create warehouse
func createWarehouse(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID

	var req CreateWarehouseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// In production:
	// 1. Check org subscription limits for warehouse count
	// 2. Create warehouse record
	// 3. Create audit log

	warehouse := gin.H{
		"id":        1,
		"org_id":    orgID,
		"name":      req.Name,
		"address":   req.Address,
		"is_active": true,
		"created_at": "2026-05-17T10:00:00Z",
	}

	response.Created(c, warehouse)
}

// GET /api/v1/warehouses/:id - Get warehouse details
func getWarehouse(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	// In production: Query warehouse with zones hierarchy
	warehouse := gin.H{
		"id":          id,
		"name":        "Main Warehouse",
		"address":     "123 Main St, City",
		"is_active":   true,
		"created_at":  "2026-01-01T00:00:00Z",
		"updated_at":  "2026-05-01T12:00:00Z",
		"zones": []gin.H{
			{
				"id":      1,
				"name":    "Aisle A",
				"level":   "aisle",
				"sub_zones": []gin.H{
					{
						"id":   2,
						"name": "Rack A1",
						"level": "rack",
					},
				},
			},
		},
	}

	response.Success(c, warehouse)
}

// UpdateWarehouseRequest for PUT /warehouses/:id
type UpdateWarehouseRequest struct {
	Name     string `json:"name" binding:"max=255"`
	Address  string `json:"address" binding:"max=500"`
	IsActive *bool  `json:"is_active"`
}

// PUT /api/v1/warehouses/:id - Update warehouse
func updateWarehouse(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req UpdateWarehouseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// In production: Update warehouse record and create audit log
	_ = id

	updated := gin.H{
		"id":         id,
		"updated_at": "2026-05-17T10:00:00Z",
		"message":    "Warehouse updated successfully",
	}

	response.Success(c, updated)
}

// GET /api/v1/warehouses/:id/zones - List zones
func listWarehouseZones(c *gin.Context) {
	warehouseID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	level := c.Query("level") // aisle, rack, bin
	parentID := c.Query("parent_id")

	// In production: Query zones filtered by warehouse_id
	zones := []gin.H{
		{
			"id":            1,
			"warehouse_id":  warehouseID,
			"name":          "Aisle A",
			"level":         "aisle",
			"parent_zone_id": nil,
		},
		{
			"id":            2,
			"warehouse_id":  warehouseID,
			"name":          "Rack A1",
			"level":         "rack",
			"parent_zone_id": 1,
		},
	}

	// Filter by level if specified
	if level != "" {
		// Filter zones by level
		_ = level
	}

	// Filter by parent zone
	if parentID != "" {
		// Filter zones by parent
		_ = parentID
	}

	total := int64(2)
	response.SuccessWithPagination(c, zones, total, 1, 50)
}

// CreateZoneRequest for POST /warehouses/:id/zones
type CreateZoneRequest struct {
	Name         string `json:"name" binding:"required,min=1,max=100"`
	Level        string `json:"level" binding:"required,oneof=aisle rack bin"`
	ParentZoneID *uint  `json:"parent_zone_id"`
}

// POST /api/v1/warehouses/:id/zones - Create zone
func createWarehouseZone(c *gin.Context) {
	warehouseID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req CreateZoneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// Validate hierarchy: rack/bin requires parent (aisle/rack)
	if req.Level != "aisle" && req.ParentZoneID == nil {
		response.BadRequest(c, "Rack and bin levels require a parent zone")
		return
	}

	// In production:
	// 1. Verify warehouse belongs to org
	// 2. If parent provided, verify it exists and belongs to warehouse
	// 3. Create zone record
	// 4. Create audit log

	zone := gin.H{
		"id":           1,
		"warehouse_id": warehouseID,
		"name":         req.Name,
		"level":        req.Level,
		"parent_zone_id": req.ParentZoneID,
		"created_at":   "2026-05-17T10:00:00Z",
	}

	response.Created(c, zone)
}