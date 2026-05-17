package handlers

import (
	"encoding/csv"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"promptory-backend/internal/models"
	"promptory-backend/pkg/response"
)

// ProductFilters for list query params
type ProductFilters struct {
	Search     string `form:"search"`
	Category   string `form:"category"`
	IsActive   *bool  `form:"is_active"`
	IsSerialized *bool `form:"is_serialized"`
	IsBundle   *bool  `form:"is_bundle"`
	Page       int    `form:"page,default=1"`
	PageSize   int    `form:"page_size,default=20"`
	SortBy     string `form:"sort_by,default=created_at"`
	SortOrder  string `form:"sort_order,default=desc"`
}

// RegisterProductRoutes registers product handler routes
func RegisterProductRoutes(rg *gin.RouterGroup) {
	products := rg.Group("/products")
	products.Use(authRequired())
	{
		products.GET("", listProducts)
		products.POST("", createProduct)
		products.GET("/:id", getProduct)
		products.PUT("/:id", updateProduct)
		products.DELETE("/:id", deleteProduct)
		products.POST("/import", importProducts)
		products.GET("/:id/movements", getProductMovements)
		products.GET("/:id/serials", getProductSerials)
	}
}

// GET /api/v1/products - List with search/filter/pagination
func listProducts(c *gin.Context) {
	var filters ProductFilters
	if err := c.ShouldBindQuery(&filters); err != nil {
		response.BadRequest(c, "Invalid query parameters: "+err.Error())
		return
	}

	// Validate pagination
	if filters.Page < 1 {
		filters.Page = 1
	}
	if filters.PageSize < 1 || filters.PageSize > 100 {
		filters.PageSize = 20
	}

	// Validate sort
	validSortFields := map[string]bool{"created_at": true, "name": true, "sku": true, "updated_at": true}
	if !validSortFields[filters.SortBy] {
		filters.SortBy = "created_at"
	}
	if filters.SortOrder != "asc" && filters.SortOrder != "desc" {
		filters.SortOrder = "desc"
	}

	// In production, build DB query with filters
	// Mock response
	products := []gin.H{
		{
			"id":            1,
			"name":          "Sample Product",
			"sku":           "SKU-001",
			"category":      "Electronics",
			"is_serialized": false,
			"is_bundle":     false,
			"is_active":     true,
			"reorder_point": 10,
			"created_at":    "2026-01-15T10:00:00Z",
		},
	}

	// Simulate filtered total count
	total := int64(1)

	response.SuccessWithPagination(c, products, total, filters.Page, filters.PageSize)
}

// CreateProductRequest for POST /products
type CreateProductRequest struct {
	Name             string                  `json:"name" binding:"required,min=1,max=255"`
	SKU              string                  `json:"sku" binding:"required,max=100"`
	Description      string                  `json:"description"`
	Category         string                  `json:"category" binding:"required,max=100"`
	Barcode          string                  `json:"barcode"`
	IsSerialized     bool                    `json:"is_serialized"`
	IsBundle         bool                    `json:"is_bundle"`
	ImageURL         string                  `json:"image_url"`
	ReorderPoint     int                     `json:"reorder_point"`
	ReorderQuantity  int                     `json:"reorder_quantity"`
	Variants         []CreateVariantRequest  `json:"variants"`
	Components       []CreateComponentRequest `json:"components"`
	CustomAttributes []map[string]interface{} `json:"custom_attributes"`
}

type CreateVariantRequest struct {
	SKU        string  `json:"sku" binding:"required,max=100"`
	Name       string  `json:"name" binding:"required,max=255"`
	Attributes []map[string]interface{} `json:"attributes"`
	Price      float64 `json:"price"`
	Cost       float64 `json:"cost"`
}

type CreateComponentRequest struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,min=1"`
}

// POST /api/v1/products - Create product
func createProduct(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID

	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// Validate bundle has components
	if req.IsBundle && len(req.Components) == 0 {
		response.BadRequest(c, "Bundle products require at least one component")
		return
	}

	// Validate variants have unique SKU
	seenSKUs := make(map[string]bool)
	for _, v := range req.Variants {
		if seenSKUs[v.SKU] {
			response.BadRequest(c, "Duplicate variant SKU: "+v.SKU)
			return
		}
		seenSKUs[v.SKU] = true
	}

	// In production: Create product in DB transaction
	productID := uint(1) // mock

	product := gin.H{
		"id":                 productID,
		"org_id":             orgID,
		"name":               req.Name,
		"sku":                req.SKU,
		"description":        req.Description,
		"category":           req.Category,
		"barcode":            req.Barcode,
		"is_serialized":      req.IsSerialized,
		"is_bundle":          req.IsBundle,
		"is_active":          true,
		"image_url":          req.ImageURL,
		"reorder_point":      req.ReorderPoint,
		"reorder_quantity":   req.ReorderQuantity,
		"variants":           req.Variants,
		"custom_attributes":  req.CustomAttributes,
		"created_at":         "2026-05-17T10:00:00Z",
	}

	response.Created(c, product)
}

// GET /api/v1/products/:id - Get product detail with stock levels
func getProduct(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	// In production: Query product with inventory levels by warehouse
	product := gin.H{
		"id":            id,
		"name":          "Sample Product",
		"sku":           "SKU-001",
		"category":      "Electronics",
		"description":   "A sample product",
		"is_serialized": false,
		"is_bundle":     false,
		"is_active":     true,
		"reorder_point": 10,
		"variants":      []interface{}{},
		"stock_levels": []gin.H{
			{
				"warehouse_id":    1,
				"warehouse_name":  "Main Warehouse",
				"quantity_on_hand": 100,
				"reserved":        5,
				"in_transit":      0,
				"damaged":         2,
			},
		},
		"created_at": "2026-01-15T10:00:00Z",
		"updated_at": "2026-05-01T12:00:00Z",
	}

	response.Success(c, product)
}

// UpdateProductRequest for PUT /products/:id
type UpdateProductRequest struct {
	Name             string                  `json:"name"`
	SKU              string                  `json:"sku"`
	Description      string                  `json:"description"`
	Category         string                  `json:"category"`
	Barcode          string                  `json:"barcode"`
	IsSerialized     *bool                   `json:"is_serialized"`
	IsBundle         *bool                   `json:"is_bundle"`
	ImageURL         string                  `json:"image_url"`
	ReorderPoint     *int                    `json:"reorder_point"`
	ReorderQuantity  *int                    `json:"reorder_quantity"`
	Variants         []CreateVariantRequest  `json:"variants"`
	Components       []CreateComponentRequest `json:"components"`
	CustomAttributes []map[string]interface{} `json:"custom_attributes"`
	IsActive         *bool                    `json:"is_active"`
}

// PUT /api/v1/products/:id - Update product
func updateProduct(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// In production: Verify product exists and update
	// Check for SKU uniqueness within org if changed
	_ = id

	updated := gin.H{
		"id":         id,
		"updated_at": "2026-05-17T10:00:00Z",
		"message":    "Product updated successfully",
	}

	response.Success(c, updated)
}

// DELETE /api/v1/products/:id - Soft delete product
func deleteProduct(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	// In production: Soft delete (set deleted_at)
	// Check for dependencies (open PO items, transfers, adjustments)
	_ = id

	response.Success(c, gin.H{
		"id":      id,
		"deleted": true,
		"message": "Product deleted successfully",
	})
}

// ImportProductsRequest for CSV import
type ImportProductsRequest struct {
	CSVData string `json:"csv_data" binding:"required"`
}

// CSVImportResult for 207 Multi-Status response
type CSVImportResult struct {
	TotalRows   int                `json:"total_rows"`
	SuccessCount int               `json:"success_count"`
	FailureCount int               `json:"failure_count"`
	Errors      []CSVImportError   `json:"errors,omitempty"`
	Imported    []gin.H            `json:"imported,omitempty"`
}

type CSVImportError struct {
	Row     int    `json:"row"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

// POST /api/v1/products/import - CSV bulk import
func importProducts(c *gin.Context) {
	var req ImportProductsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	if req.CSVData == "" {
		response.BadRequest(c, "CSV data is required")
		return
	}

	reader := csv.NewReader(strings.NewReader(req.CSVData))
	records, err := reader.ReadAll()
	if err != nil {
		response.BadRequest(c, "Invalid CSV format: "+err.Error())
		return
	}

	if len(records) < 2 { // header + at least one row
		response.BadRequest(c, "CSV must have header and at least one data row")
		return
	}

	result := CSVImportResult{
		TotalRows:   len(records) - 1, // exclude header
		SuccessCount: 0,
		FailureCount: 0,
		Errors:      []CSVImportError{},
		Imported:    []gin.H{},
	}

	// Parse header
	headers := records[0]

	// Validate required headers
	requiredHeaders := []string{"name", "sku", "category"}
	for _, req := range requiredHeaders {
		found := false
		for _, h := range headers {
			if strings.ToLower(h) == req {
				found = true
				break
			}
		}
		if !found {
			result.FailureCount = result.TotalRows
			result.Errors = append(result.Errors, CSVImportError{
				Row:     0,
				Field:   "header",
				Message: "Missing required column: " + req,
			})
			response.MultiStatus(c, result)
			return
		}
	}

	// Process each row
	for i, record := range records[1:] {
		rowNum := i + 2 // 1-indexed, accounting for header
		if len(record) < len(headers) {
			result.FailureCount++
			result.Errors = append(result.Errors, CSVImportError{
				Row:     rowNum,
				Field:   "row",
				Message: "Incomplete row, expected "+strconv.Itoa(len(headers))+" columns got "+strconv.Itoa(len(record)),
			})
			continue
		}

		// Map columns to fields
		rowMap := make(map[string]string)
		for j, header := range headers {
			rowMap[strings.ToLower(strings.TrimSpace(header))] = strings.TrimSpace(record[j])
		}

		// Validate required fields
		if rowMap["name"] == "" {
			result.FailureCount++
			result.Errors = append(result.Errors, CSVImportError{
				Row:     rowNum,
				Field:   "name",
				Message: "Name is required",
			})
			continue
		}
		if rowMap["sku"] == "" {
			result.FailureCount++
			result.Errors = append(result.Errors, CSVImportError{
				Row:     rowNum,
				Field:   "sku",
				Message: "SKU is required",
			})
			continue
		}

		// In production: Insert into DB
		result.SuccessCount++
		result.Imported = append(result.Imported, gin.H{
			"row":      rowNum,
			"name":     rowMap["name"],
			"sku":      rowMap["sku"],
			"category": rowMap["category"],
			"imported": true,
		})
	}

	response.MultiStatus(c, result)
}

// GET /api/v1/products/:id/movements - Get stock movements for product
func getProductMovements(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	_ = id

	warehouseID := c.Query("warehouse_id")
	movementType := c.Query("type")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// In production: Query stock_movements filtered by product_id
	movements := []gin.H{
		{
			"id":            1,
			"type":          models.MovementIn,
			"quantity":      50,
			"warehouse_id":   1,
			"warehouse_name": "Main Warehouse",
			"reference_type": "purchase_order",
			"reference_id":   1,
			"notes":         "PO #12345 received",
			"user_id":       1,
			"user_name":     "John Doe",
			"created_at":   "2026-05-15T10:00:00Z",
		},
		{
			"id":            2,
			"type":          models.MovementOut,
			"quantity":      10,
			"warehouse_id":   1,
			"warehouse_name": "Main Warehouse",
			"reference_type": "sale",
			"reference_id":   nil,
			"notes":         "Sale order #S-001",
			"user_id":       1,
			"user_name":     "John Doe",
			"created_at":   "2026-05-10T14:30:00Z",
		},
	}

	// Filter by query params (mock)
	if warehouseID != "" {
		// Filter movements by warehouse
		_ = warehouseID
	}
	if movementType != "" {
		// Filter by movement type
		_ = movementType
	}

	total := int64(2)
	response.SuccessWithPagination(c, movements, total, page, pageSize)
}

// GET /api/v1/products/:id/serials - Get serial numbers for serialized product
func getProductSerials(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	status := c.Query("status") // available, sold, damaged
	warehouseID := c.Query("warehouse_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 50
	}

	// In production: Query serial_numbers filtered by product_id
	serials := []gin.H{
		{
			"id":           1,
			"serial":       "SN-001-001",
			"warehouse_id": 1,
			"warehouse_name": "Main Warehouse",
			"status":       "available",
			"created_at":   "2026-05-15T10:00:00Z",
		},
		{
			"id":           2,
			"serial":       "SN-001-002",
			"warehouse_id": 1,
			"warehouse_name": "Main Warehouse",
			"status":       "available",
			"created_at":   "2026-05-15T10:00:00Z",
		},
	}

	// Filter by query params
	if status != "" {
		_ = status
	}
	if warehouseID != "" {
		_ = warehouseID
	}

	// Check if product is serialized
	// In production: Verify product.is_serialized == true
	_ = id

	total := int64(2)
	response.SuccessWithPagination(c, serials, total, page, pageSize)
}