package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"promptory-backend/internal/models"
)

type InventoryRepository struct {
	*BaseRepository
}

func NewInventoryRepository(db *gorm.DB) *InventoryRepository {
	return &InventoryRepository{NewBaseRepository(db)}
}

// InventorySearchRequest holds filter parameters for inventory queries.
type InventorySearchRequest struct {
	OrgID       string
	ProductID   string
	WarehouseID string
	ZoneID      *string
	BelowPoint  bool
	Pagination  Pagination
}

// InventoryView is a flattened inventory result joined with product + warehouse names.
type InventoryView struct {
	models.Inventory
	ProductName   string `json:"product_name"`
	ProductSKU    string `json:"product_sku"`
	WarehouseName string `json:"warehouse_name"`
	ReorderPoint  int    `json:"reorder_point"`
}

// Search returns paginated inventory rows with joined product/warehouse names.
func (r *InventoryRepository) Search(ctx context.Context, req InventorySearchRequest) ([]InventoryView, int64, error) {
	db := r.DB().WithContext(ctx).Model(&models.Inventory{}).Where("inventories.org_id = ?", req.OrgID)
	if req.ProductID != "" {
		db = db.Where("inventories.product_id = ?", req.ProductID)
	}
	if req.WarehouseID != "" {
		db = db.Where("inventories.warehouse_id = ?", req.WarehouseID)
	}
	if req.ZoneID != nil {
		db = db.Where("inventories.zone_id = ?", *req.ZoneID)
	}
	if req.BelowPoint {
		db = db.Where("inventories.quantity_on_hand <= products.reorder_point")
	}

	var total int64
	if err := db.
		Joins("JOIN products ON products.id = inventories.product_id").
		Joins("JOIN warehouses ON warehouses.id = inventories.warehouse_id").
		Count(&total).Error; err != nil {
		return nil, 0, NewRepositoryError("Search.Count", err)
	}

	page, size := req.Pagination.Normalize()
	var out []InventoryView
	if err := db.
		Select("inventories.*, products.name AS product_name, products.sku AS product_sku, products.reorder_point AS reorder_point, warehouses.name AS warehouse_name").
		Joins("JOIN products ON products.id = inventories.product_id").
		Joins("JOIN warehouses ON warehouses.id = inventories.warehouse_id").
		Order("inventories.updated_at DESC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&out).Error; err != nil {
		return nil, 0, NewRepositoryError("Search", err)
	}
	return out, total, nil
}

// GetByProductAndWarehouse returns a single inventory row, or ErrNotFound.
func (r *InventoryRepository) GetByProductAndWarehouse(ctx context.Context, orgID, productID, warehouseID string) (*models.Inventory, error) {
	var inv models.Inventory
	if err := r.DB().WithContext(ctx).
		Where("org_id = ? AND product_id = ? AND warehouse_id = ?", orgID, productID, warehouseID).
		First(&inv).Error; err != nil {
		if IsGormNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, NewRepositoryError("GetByProductAndWarehouse", err)
	}
	return &inv, nil
}

// CreateOrGet returns the existing row or inserts a zero-quantity one.
func (r *InventoryRepository) CreateOrGet(ctx context.Context, orgID, productID, warehouseID string) (*models.Inventory, error) {
	var inv models.Inventory
	err := r.DB().WithContext(ctx).
		Where("org_id = ? AND product_id = ? AND warehouse_id = ?", orgID, productID, warehouseID).
		First(&inv).Error
	if err == nil {
		return &inv, nil
	}
	if !IsGormNotFound(err) {
		return nil, NewRepositoryError("CreateOrGet", err)
	}
	inv = models.Inventory{
		OrgID:       orgID,
		ProductID:   productID,
		WarehouseID: warehouseID,
	}
	if err := r.DB().WithContext(ctx).Create(&inv).Error; err != nil {
		return nil, NewRepositoryError("CreateOrGet.Create", err)
	}
	return &inv, nil
}

// AdjustQuantity atomically adds `delta` to quantity_on_hand using SELECT FOR
// UPDATE to avoid lost updates under concurrent writes (EC-1 in the spec).
// Returns the updated row.
func (r *InventoryRepository) AdjustQuantity(ctx context.Context, orgID, productID, warehouseID string, delta int) (*models.Inventory, error) {
	var inv models.Inventory
	err := r.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("org_id = ? AND product_id = ? AND warehouse_id = ?", orgID, productID, warehouseID).
			First(&inv).Error; err != nil {
			if IsGormNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		if inv.QuantityOnHand+delta < 0 {
			return ErrInvalidInput
		}
		if err := tx.Model(&inv).Update("quantity_on_hand", gorm.Expr("quantity_on_hand + ?", delta)).Error; err != nil {
			return err
		}
		inv.QuantityOnHand += delta
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

// Reserve / Unreserve are atomic helpers for cart/order flows.

func (r *InventoryRepository) Reserve(ctx context.Context, orgID, productID, warehouseID string, qty int) error {
	if qty <= 0 {
		return ErrInvalidInput
	}
	return r.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var inv models.Inventory
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("org_id = ? AND product_id = ? AND warehouse_id = ?", orgID, productID, warehouseID).
			First(&inv).Error; err != nil {
			if IsGormNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		if inv.QuantityOnHand-inv.Reserved < qty {
			return ErrInvalidInput
		}
		return tx.Model(&inv).Update("reserved", gorm.Expr("reserved + ?", qty)).Error
	})
}

func (r *InventoryRepository) Unreserve(ctx context.Context, orgID, productID, warehouseID string, qty int) error {
	if qty <= 0 {
		return ErrInvalidInput
	}
	return r.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var inv models.Inventory
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("org_id = ? AND product_id = ? AND warehouse_id = ?", orgID, productID, warehouseID).
			First(&inv).Error; err != nil {
			if IsGormNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		release := qty
		if release > inv.Reserved {
			release = inv.Reserved
		}
		return tx.Model(&inv).Update("reserved", gorm.Expr("reserved - ?", release)).Error
	})
}

// LowStock returns inventory rows at or below the product's reorder point.
func (r *InventoryRepository) LowStock(ctx context.Context, orgID string) ([]InventoryView, error) {
	var out []InventoryView
	err := r.DB().WithContext(ctx).
		Table("inventories").
		Select("inventories.*, products.name AS product_name, products.sku AS product_sku, products.reorder_point AS reorder_point, warehouses.name AS warehouse_name").
		Joins("JOIN products ON products.id = inventories.product_id").
		Joins("JOIN warehouses ON warehouses.id = inventories.warehouse_id").
		Where("inventories.org_id = ? AND products.is_active = ? AND inventories.quantity_on_hand <= products.reorder_point", orgID, true).
		Order("inventories.updated_at DESC").
		Find(&out).Error
	if err != nil {
		return nil, NewRepositoryError("LowStock", err)
	}
	return out, nil
}

// Overstock returns inventory rows where on-hand exceeds the supplied threshold.
func (r *InventoryRepository) Overstock(ctx context.Context, orgID string, threshold int) ([]InventoryView, error) {
	var out []InventoryView
	err := r.DB().WithContext(ctx).
		Table("inventories").
		Select("inventories.*, products.name AS product_name, products.sku AS product_sku, products.reorder_point AS reorder_point, warehouses.name AS warehouse_name").
		Joins("JOIN products ON products.id = inventories.product_id").
		Joins("JOIN warehouses ON warehouses.id = inventories.warehouse_id").
		Where("inventories.org_id = ? AND inventories.quantity_on_hand >= ?", orgID, threshold).
		Order("inventories.quantity_on_hand DESC").
		Find(&out).Error
	if err != nil {
		return nil, NewRepositoryError("Overstock", err)
	}
	return out, nil
}
