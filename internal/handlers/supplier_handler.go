package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"promptory-backend/pkg/response"
)

// SupplierFilters for list query params
type SupplierFilters struct {
	Search string `form:"search"`
	Page   int    `form:"page,default=1"`
	PageSize int  `form:"page_size,default=20"`
}

// RegisterSupplierRoutes registers supplier handler routes
func RegisterSupplierRoutes(rg *gin.RouterGroup) {
	suppliers := rg.Group("/suppliers")
	suppliers.Use(authRequired())
	{
		suppliers.GET("", listSuppliers)
		suppliers.POST("", createSupplier)
		suppliers.GET("/:id", getSupplier)
		suppliers.PUT("/:id", updateSupplier)
		suppliers.DELETE("/:id", deleteSupplier)
		suppliers.GET("/:id/products", getSupplierProducts)
	}
}

// GET /api/v1/suppliers - List suppliers
func listSuppliers(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID

	var filters SupplierFilters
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

	// In production: Query suppliers with org filter and search
	suppliers := []gin.H{
		{
			"id":               1,
			"name":             "Acme Corp",
			"contact_person":   "Jane Smith",
			"email":            "jane@acme.com",
			"phone":            "+1-555-0100",
			"address":          "123 Business Ave",
			"lead_time_days":   7,
			"reliability_score": 0.95,
			"product_count":    25,
		},
		{
			"id":               2,
			"name":             "Global Supplies",
			"contact_person":   "Bob Johnson",
			"email":            "bob@globalsupplies.com",
			"phone":            "+1-555-0200",
			"address":          "456 Commerce St",
			"lead_time_days":   14,
			"reliability_score": 0.85,
			"product_count":    10,
		},
	}

	total := int64(2)
	response.SuccessWithPagination(c, suppliers, total, filters.Page, filters.PageSize)
}

// CreateSupplierRequest for POST /suppliers
type CreateSupplierRequest struct {
	Name          string `json:"name" binding:"required,min=1,max=255"`
	ContactPerson string `json:"contact_person" binding:"max=255"`
	Email         string `json:"email" binding:"email"`
	Phone         string `json:"phone" binding:"max=50"`
	Address       string `json:"address" binding:"max=500"`
	LeadTimeDays  int    `json:"lead_time_days"`
}

// POST /api/v1/suppliers - Create supplier
func createSupplier(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID

	var req CreateSupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// In production:
	// 1. Create supplier record
	// 2. Create audit log

	supplier := gin.H{
		"id":              1,
		"org_id":          orgID,
		"name":            req.Name,
		"contact_person":  req.ContactPerson,
		"email":           req.Email,
		"phone":           req.Phone,
		"address":         req.Address,
		"lead_time_days":  req.LeadTimeDays,
		"reliability_score": 0.0,
		"created_at":      "2026-05-17T10:00:00Z",
	}

	response.Created(c, supplier)
}

// GET /api/v1/suppliers/:id - Get supplier details
func getSupplier(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	// In production: Query supplier with purchase order stats
	supplier := gin.H{
		"id":                id,
		"name":              "Acme Corp",
		"contact_person":    "Jane Smith",
		"email":             "jane@acme.com",
		"phone":             "+1-555-0100",
		"address":           "123 Business Ave",
		"lead_time_days":    7,
		"reliability_score": 0.95,
		"stats": gin.H{
			"total_orders":    50,
			"pending_orders":  3,
			"total_spent":     25000.00,
			"avg_lead_time":   6.5,
		},
		"created_at": "2026-01-15T10:00:00Z",
		"updated_at": "2026-05-01T12:00:00Z",
	}

	response.Success(c, supplier)
}

// UpdateSupplierRequest for PUT /suppliers/:id
type UpdateSupplierRequest struct {
	Name          *string `json:"name" binding:"max=255"`
	ContactPerson *string `json:"contact_person" binding:"max=255"`
	Email         *string `json:"email" binding:"email"`
	Phone         *string `json:"phone" binding:"max=50"`
	Address       *string `json:"address" binding:"max=500"`
	LeadTimeDays  *int    `json:"lead_time_days"`
}

// PUT /api/v1/suppliers/:id - Update supplier
func updateSupplier(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req UpdateSupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// In production: Update supplier and create audit log
	_ = id

	updated := gin.H{
		"id":         id,
		"updated_at": "2026-05-17T10:00:00Z",
		"message":    "Supplier updated successfully",
	}

	response.Success(c, updated)
}

// DELETE /api/v1/suppliers/:id - Soft delete supplier
func deleteSupplier(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	// In production:
	// 1. Check for dependencies (active POs)
	// 2. Soft delete supplier
	// 3. Create audit log

	_ = id

	response.Success(c, gin.H{
		"id":      id,
		"deleted": true,
		"message": "Supplier deleted successfully",
	})
}

// GET /api/v1/suppliers/:id/products - Get products from supplier
func getSupplierProducts(c *gin.Context) {
	supplierID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	_ = supplierID

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// In production: Query products linked to supplier via purchase orders
	products := []gin.H{
		{
			"id":           1,
			"name":         "Sample Product",
			"sku":          "SKU-001",
			"category":     "Electronics",
			"last_po_date": "2026-05-01T10:00:00Z",
			"avg_cost":     20.00,
		},
	}

	total := int64(1)
	response.SuccessWithPagination(c, products, total, page, pageSize)
}