//go:build wip
// +build wip

package services

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"promptory-backend/internal/models"
	"promptory-backend/internal/repository"
)

// ExportService handles CSV export and report generation
type ExportService struct {
	productRepo       repository.ProductRepository
	inventoryRepo     repository.InventoryRepository
	stockMovementRepo repository.StockMovementRepository
}

// NewExportService creates a new export service
func NewExportService(
	productRepo repository.ProductRepository,
	inventoryRepo repository.InventoryRepository,
	stockMovementRepo repository.StockMovementRepository,
) *ExportService {
	return &ExportService{
		productRepo:       productRepo,
		inventoryRepo:     inventoryRepo,
		stockMovementRepo: stockMovementRepo,
	}
}

// ExportType represents the type of export
type ExportType string

const (
	ExportProducts   ExportType = "products"
	ExportInventory  ExportType = "inventory"
	ExportMovements  ExportType = "movements"
)

// ExportOptions represents export configuration
type ExportOptions struct {
	Type      ExportType
	OrgID     string
	Limit     int
	Offset    int
	WarehouseID string
}

// ExportResult represents the result of an export operation
type ExportResult struct {
	Data     []byte
	FileName string
	MimeType string
	Count    int
}

// ExportProductsCSV exports products to CSV format
func (s *ExportService) ExportProductsCSV(ctx context.Context, orgID string, limit, offset int) (*ExportResult, error) {
	products, err := s.productRepo.GetByOrg(ctx, orgID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get products: %w", err)
	}

	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	headers := []string{"ID", "SKU", "Name", "Description", "Category", "Unit", "Serialized", "Bundle", "Reorder Point", "Min Stock", "Max Stock", "Created At"}
	if err := writer.Write(headers); err != nil {
		return nil, fmt.Errorf("failed to write CSV headers: %w", err)
	}

	for _, p := range products {
		row := []string{
			p.ID,
			p.SKU,
			p.Name,
			p.Description,
			p.CategoryID,
			p.Unit,
			fmt.Sprintf("%t", p.IsSerialized),
			fmt.Sprintf("%t", p.IsBundle),
			fmt.Sprintf("%d", p.ReorderPoint),
			fmt.Sprintf("%d", p.MinStock),
			fmt.Sprintf("%d", p.MaxStock),
			p.CreatedAt.Format(time.RFC3339),
		}
		if err := writer.Write(row); err != nil {
			return nil, fmt.Errorf("failed to write CSV row: %w", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("CSV writer error: %w", err)
	}

	return &ExportResult{
		Data:     buf.Bytes(),
		FileName: fmt.Sprintf("products_%s_%s.csv", orgID, time.Now().Format("20060102_150405")),
		MimeType: "text/csv",
		Count:    len(products),
	}, nil
}

// ExportInventoryCSV exports inventory levels to CSV format
func (s *ExportService) ExportInventoryCSV(ctx context.Context, orgID string, warehouseID string) (*ExportResult, error) {
	inventory, err := s.inventoryRepo.GetByOrg(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to get inventory: %w", err)
	}

	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	headers := []string{"Product ID", "Warehouse ID", "Zone ID", "Variant ID", "Quantity On Hand", "Reserved", "In Transit", "Damaged", "Updated At"}
	if err := writer.Write(headers); err != nil {
		return nil, fmt.Errorf("failed to write CSV headers: %w", err)
	}

	for _, inv := range inventory {
		if warehouseID != "" && inv.WarehouseID != warehouseID {
			continue
		}

		row := []string{
			inv.ProductID,
			inv.WarehouseID,
			inv.ZoneID,
			inv.VariantID,
			fmt.Sprintf("%d", inv.QuantityOnHand),
			fmt.Sprintf("%d", inv.Reserved),
			fmt.Sprintf("%d", inv.InTransit),
			fmt.Sprintf("%d", inv.Damaged),
			inv.UpdatedAt.Format(time.RFC3339),
		}
		if err := writer.Write(row); err != nil {
			return nil, fmt.Errorf("failed to write CSV row: %w", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("CSV writer error: %w", err)
	}

	return &ExportResult{
		Data:     buf.Bytes(),
		FileName: fmt.Sprintf("inventory_%s_%s.csv", orgID, time.Now().Format("20060102_150405")),
		MimeType: "text/csv",
		Count:    len(inventory),
	}, nil
}

// ExportMovementsCSV exports stock movements to CSV format
func (s *ExportService) ExportMovementsCSV(ctx context.Context, orgID string, limit, offset int) (*ExportResult, error) {
	movements, err := s.stockMovementRepo.GetByOrg(ctx, orgID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get movements: %w", err)
	}

	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	headers := []string{"ID", "Product ID", "Warehouse ID", "Type", "Quantity", "Reference Type", "Reference ID", "User ID", "Notes", "Created At"}
	if err := writer.Write(headers); err != nil {
		return nil, fmt.Errorf("failed to write CSV headers: %w", err)
	}

	for _, m := range movements {
		row := []string{
			m.ID,
			m.ProductID,
			m.WarehouseID,
			m.Type,
			fmt.Sprintf("%d", m.Quantity),
			m.ReferenceType,
			m.ReferenceID,
			m.UserID,
			m.Notes,
			m.CreatedAt.Format(time.RFC3339),
		}
		if err := writer.Write(row); err != nil {
			return nil, fmt.Errorf("failed to write CSV row: %w", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("CSV writer error: %w", err)
	}

	return &ExportResult{
		Data:     buf.Bytes(),
		FileName: fmt.Sprintf("movements_%s_%s.csv", orgID, time.Now().Format("20060102_150405")),
		MimeType: "text/csv",
		Count:    len(movements),
	}, nil
}

// ExportWithOptions exports data based on provided options
func (s *ExportService) ExportWithOptions(ctx context.Context, opts ExportOptions) (*ExportResult, error) {
	switch opts.Type {
	case ExportProducts:
		return s.ExportProductsCSV(ctx, opts.OrgID, opts.Limit, opts.Offset)
	case ExportInventory:
		return s.ExportInventoryCSV(ctx, opts.OrgID, opts.WarehouseID)
	case ExportMovements:
		return s.ExportMovementsCSV(ctx, opts.OrgID, opts.Limit, opts.Offset)
	default:
		return nil, fmt.Errorf("unsupported export type: %s", opts.Type)
	}
}

// GenerateInventoryReport generates a comprehensive inventory report
func (s *ExportService) GenerateInventoryReport(ctx context.Context, orgID string) (*Report, error) {
	inventory, err := s.inventoryRepo.GetByOrg(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to get inventory: %w", err)
	}

	report := &Report{
		GeneratedAt: time.Now(),
		OrgID:       orgID,
		Summary:     make(map[string]interface{}),
	}

	var totalQty, lowStockCount, outOfStockCount int

	for _, inv := range inventory {
		totalQty += inv.QuantityOnHand

		if inv.QuantityOnHand == 0 {
			outOfStockCount++
		} else if inv.QuantityOnHand < 10 {
			lowStockCount++
		}
	}

	report.Summary["total_quantity"] = totalQty
	report.Summary["low_stock_count"] = lowStockCount
	report.Summary["out_of_stock_count"] = outOfStockCount
	report.Summary["total_locations"] = len(inventory)

	movements, _ := s.stockMovementRepo.GetByOrg(ctx, orgID, 100, 0)
	report.Summary["recent_movements"] = len(movements)

	return report, nil
}

// GenerateLowStockReport generates a report of all low-stock items
func (s *ExportService) GenerateLowStockReport(ctx context.Context, orgID string, threshold int) (*LowStockReport, error) {
	inventory, err := s.inventoryRepo.GetByOrg(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to get inventory: %w", err)
	}

	report := &LowStockReport{
		GeneratedAt: time.Now(),
		OrgID:       orgID,
		Threshold:   threshold,
		Items:       []LowStockItem{},
	}

	for _, inv := range inventory {
		if inv.QuantityOnHand <= threshold {
			report.Items = append(report.Items, LowStockItem{
				ProductID:     inv.ProductID,
				WarehouseID:   inv.WarehouseID,
				CurrentQty:    inv.QuantityOnHand,
				Threshold:     threshold,
				Severity:      s.calculateSeverity(inv.QuantityOnHand, threshold),
			})
		}
	}

	return report, nil
}

// calculateSeverity determines severity level based on stock vs threshold
func (s *ExportService) calculateSeverity(currentQty, threshold int) string {
	if currentQty == 0 {
		return "critical"
	}
	ratio := float64(currentQty) / float64(threshold)
	if ratio < 0.5 {
		return "high"
	} else if ratio < 1.0 {
		return "medium"
	}
	return "low"
}

// GenerateMovementSummary generates a summary of stock movements
func (s *ExportService) GenerateMovementSummary(ctx context.Context, orgID string, days int) (*MovementSummary, error) {
	cutoffDate := time.Now().AddDate(0, 0, -days)
	movements, err := s.stockMovementRepo.GetByOrg(ctx, orgID, 1000, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get movements: %w", err)
	}

	summary := &MovementSummary{
		GeneratedAt: time.Now(),
		OrgID:        orgID,
		Period:       fmt.Sprintf("last_%d_days", days),
		Inbound:      0,
		Outbound:     0,
		Transfers:    0,
		Adjustments:  0,
	}

	for _, m := range movements {
		if m.CreatedAt.Before(cutoffDate) {
			continue
		}

		switch m.Type {
		case "in":
			summary.Inbound += m.Quantity
		case "out":
			summary.Outbound += m.Quantity
		case "transfer_in", "transfer_out":
			summary.Transfers += m.Quantity
		case "adjustment":
			summary.Adjustments += m.Quantity
		}
	}

	return summary, nil
}

// Report represents a general report
type Report struct {
	GeneratedAt time.Time              `json:"generated_at"`
	OrgID       string                  `json:"org_id"`
	Summary     map[string]interface{}  `json:"summary"`
}

// LowStockReport represents low stock items report
type LowStockReport struct {
	GeneratedAt time.Time       `json:"generated_at"`
	OrgID       string          `json:"org_id"`
	Threshold   int             `json:"threshold"`
	Items       []LowStockItem  `json:"items"`
}

// LowStockItem represents a single low stock item
type LowStockItem struct {
	ProductID   string `json:"product_id"`
	WarehouseID string `json:"warehouse_id"`
	CurrentQty  int    `json:"current_qty"`
	Threshold   int    `json:"threshold"`
	Severity    string `json:"severity"`
}

// MovementSummary represents stock movement summary
type MovementSummary struct {
	GeneratedAt time.Time `json:"generated_at"`
	OrgID       string    `json:"org_id"`
	Period      string    `json:"period"`
	Inbound     int       `json:"inbound"`
	Outbound    int       `json:"outbound"`
	Transfers   int       `json:"transfers"`
	Adjustments int       `json:"adjustments"`
}

// ExportJSON exports data to JSON format
func (s *ExportService) ExportJSON(ctx context.Context, opts ExportOptions) ([]byte, error) {
	var result interface{}
	var err error

	switch opts.Type {
	case ExportProducts:
		var products []*models.Product
		products, err = s.productRepo.GetByOrg(ctx, opts.OrgID, opts.Limit, opts.Offset)
		result = products
	case ExportInventory:
		var inventory []*models.Inventory
		inventory, err = s.inventoryRepo.GetByOrg(ctx, opts.OrgID)
		result = inventory
	case ExportMovements:
		var movements []*models.StockMovement
		movements, err = s.stockMovementRepo.GetByOrg(ctx, opts.OrgID, opts.Limit, opts.Offset)
		result = movements
	}

	if err != nil {
		return nil, fmt.Errorf("failed to export data: %w", err)
	}

	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON: %w", err)
	}

	return data, nil
}

func init() {
	_ = log.Println // ensure log is used
}