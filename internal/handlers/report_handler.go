package handlers

import (
	"encoding/csv"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"promptory-backend/pkg/response"
)

// ReportFilters for report query params
type ReportFilters struct {
	StartDate     string `form:"start_date"`
	EndDate       string `form:"end_date"`
	WarehouseID   *uint  `form:"warehouse_id"`
	Category      string `form:"category"`
	Page          int    `form:"page,default=1"`
	PageSize      int    `form:"page_size,default=50"`
}

// RegisterReportRoutes registers report handler routes
func RegisterReportRoutes(rg *gin.RouterGroup) {
	reports := rg.Group("/reports")
	reports.Use(authRequired())
	{
		reports.GET("/summary", getSummaryReport)
		reports.GET("/valuation", getValuationReport)
		reports.GET("/movements", getMovementReport)
		reports.GET("/forecast", getForecastReport)
		reports.GET("/reorder", getReorderReport)
		reports.GET("/export", exportReport)
	}
}

// GET /api/v1/reports/summary - Dashboard summary
func getSummaryReport(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID

	// In production: Aggregate inventory stats
	summary := gin.H{
		"total_products":    150,
		"total_warehouses":  3,
		"total_suppliers":   12,
		"low_stock_count":   5,
		"pending_orders":    8,
		"pending_transfers": 2,
		"pending_adjustments": 3,
		"total_value":       125000.00,
		"period": gin.H{
			"start_date": "2026-05-01",
			"end_date":   "2026-05-17",
		},
	}

	response.Success(c, summary)
}

// GET /api/v1/reports/valuation - Inventory valuation report
func getValuationReport(c *gin.Context) {
	var filters ReportFilters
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

	// In production: Calculate inventory valuation
	valuation := []gin.H{
		{
			"product_id":    1,
			"product_name":  "Sample Product",
			"product_sku":   "SKU-001",
			"warehouse_id":  1,
			"warehouse_name": "Main Warehouse",
			"quantity_on_hand": 100,
			"unit_cost":     20.00,
			"total_value":   2000.00,
		},
	}

	total := int64(1)

	// Summary by category
	byCategory := gin.H{
		"Electronics": gin.H{
			"total_quantity": 250,
			"total_value":   12500.00,
		},
		"Clothing": gin.H{
			"total_quantity": 500,
			"total_value":    7500.00,
		},
	}

	response.Success(c, gin.H{
		"items":       valuation,
		"total":       total,
		"total_value": 20000.00,
		"by_category": byCategory,
		"filters":     filters,
	})
}

// GET /api/v1/reports/movements - Stock movement history
func getMovementReport(c *gin.Context) {
	var filters ReportFilters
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

	// In production: Query stock movements with aggregation
	movements := []gin.H{
		{
			"date":          "2026-05-15",
			"type":          "in",
			"product_count": 5,
			"total_quantity": 150,
		},
		{
			"date":          "2026-05-14",
			"type":          "out",
			"product_count": 3,
			"total_quantity": 75,
		},
	}

	// Summary by type
	byType := gin.H{
		"in":            gin.H{"count": 25, "quantity": 5000},
		"out":           gin.H{"count": 30, "quantity": 3000},
		"transfer_out": gin.H{"count": 10, "quantity": 200},
		"transfer_in":  gin.H{"count": 10, "quantity": 200},
		"adjustment":   gin.H{"count": 5, "quantity": -10},
	}

	response.Success(c, gin.H{
		"daily":     movements,
		"by_type":   byType,
		"filters":   filters,
		"page":      filters.Page,
		"page_size": filters.PageSize,
	})
}

// GET /api/v1/reports/forecast - Stock forecast
func getForecastReport(c *gin.Context) {
	productID := c.Query("product_id")
	days := c.DefaultQuery("days", "30")

	// In production: Calculate forecasted demand based on historical data
	forecast := []gin.H{
		{
			"product_id":   1,
			"product_name": "Sample Product",
			"product_sku": "SKU-001",
			"current_stock": 100,
			"avg_daily_usage": 5,
			"days_until_stockout": 20,
			"projected_date": "2026-06-06",
			"recommended_order": 150,
			"forecast": []gin.H{
				{"date": "2026-05-18", "projected_qty": 95},
				{"date": "2026-05-19", "projected_qty": 90},
				{"date": "2026-05-20", "projected_qty": 85},
			},
		},
	}

	if productID != "" {
		// Filter to single product
		_ = productID
	}

	_ = days // forecast period

	response.Success(c, gin.H{
		"products": forecast,
		"period":   days + " days",
	})
}

// GET /api/v1/reports/reorder - Reorder recommendations
func getReorderReport(c *gin.Context) {
	orgID, _ := c.Get(ContextOrgID)
	_ = orgID
	warehouseID := c.Query("warehouse_id")

	// In production: Generate reorder recommendations based on reorder_point and lead time
	recommendations := []gin.H{
		{
			"product_id":       1,
			"product_name":     "Sample Product",
			"product_sku":      "SKU-001",
			"warehouse_id":     1,
			"warehouse_name":   "Main Warehouse",
			"current_stock":    5,
			"reorder_point":    10,
			"reorder_quantity": 20,
			"supplier_id":     1,
			"supplier_name":   "Acme Corp",
			"lead_time_days":   7,
			"priority":         "high",
			"notes":            "Stock below reorder point",
		},
	}

	if warehouseID != "" {
		// Filter by warehouse
		_ = warehouseID
	}

	total := int64(1)

	response.SuccessWithPagination(c, recommendations, total, 1, 50)
}

// ExportReportRequest for export parameters
type ExportReportRequest struct {
	ReportType string `json:"report_type" binding:"required,oneof=inventory valuation movements forecast reorder"`
	Format     string `json:"format" binding:"oneof=csv json"`
	Filters    ReportFilters `json:"filters"`
}

// GET /api/v1/reports/export - Export report data
func exportReport(c *gin.Context) {
	reportType := c.Query("report_type")
	format := c.DefaultQuery("format", "csv")

	if reportType == "" {
		response.BadRequest(c, "report_type query parameter is required")
		return
	}

	validTypes := map[string]bool{
		"inventory": true,
		"valuation": true,
		"movements": true,
		"forecast":  true,
		"reorder":   true,
	}
	if !validTypes[reportType] {
		response.BadRequest(c, "Invalid report_type")
		return
	}

	if format != "csv" && format != "json" {
		response.BadRequest(c, "Invalid format, must be csv or json")
		return
	}

	// In production: Generate report data based on type and filters
	var data []map[string]interface{}
	var filename string

	switch reportType {
	case "inventory":
		data = []map[string]interface{}{
			{"product_name": "Sample Product", "sku": "SKU-001", "quantity": 100},
		}
		filename = "inventory_export.csv"
	case "valuation":
		data = []map[string]interface{}{
			{"product_name": "Sample Product", "sku": "SKU-001", "quantity": 100, "unit_cost": 20.00, "total_value": 2000.00},
		}
		filename = "valuation_export.csv"
	case "movements":
		data = []map[string]interface{}{
			{"date": "2026-05-15", "type": "in", "quantity": 50},
		}
		filename = "movements_export.csv"
	case "forecast":
		data = []map[string]interface{}{
			{"product_name": "Sample Product", "projected_stockout": "2026-06-06"},
		}
		filename = "forecast_export.csv"
	case "reorder":
		data = []map[string]interface{}{
			{"product_name": "Sample Product", "current_stock": 5, "reorder_quantity": 20},
		}
		filename = "reorder_export.csv"
	}

	if format == "csv" {
		// Generate CSV
		var sb strings.Builder
		writer := csv.NewWriter(&sb)

		// Write header
		if len(data) > 0 {
			headers := []string{}
			for k := range data[0] {
				headers = append(headers, k)
			}
			writer.Write(headers)

			// Write rows
			for _, row := range data {
				values := []string{}
				for _, h := range headers {
					if v, ok := row[h]; ok {
						values = append(values, fmt.Sprintf("%v", v))
					} else {
						values = append(values, "")
					}
				}
				writer.Write(values)
			}
		}

		writer.Flush()

		c.Header("Content-Description", "File Transfer")
		c.Header("Content-Disposition", "attachment; filename="+filename)
		c.Data(200, "text/csv", []byte(sb.String()))
		return
	}

	// JSON format
	response.Success(c, gin.H{
		"report_type": reportType,
		"generated_at": "2026-05-17T10:00:00Z",
		"data":        data,
	})
}