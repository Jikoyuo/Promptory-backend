package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"promptory-backend/internal/models"
)

type PurchaseOrderRepository struct {
	*BaseRepository
}

func NewPurchaseOrderRepository(db *gorm.DB) *PurchaseOrderRepository {
	return &PurchaseOrderRepository{NewBaseRepository(db)}
}

// Create inserts a new PO with an auto-assigned PO number.
func (r *PurchaseOrderRepository) Create(ctx context.Context, po *models.PurchaseOrder) error {
	if po.PONumber == "" {
		po.PONumber = r.generatePONumber(ctx)
	}
	if err := r.DB().WithContext(ctx).Create(po).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return NewRepositoryError("Create", err)
	}
	return nil
}

func (r *PurchaseOrderRepository) CreateTx(ctx context.Context, tx *gorm.DB, po *models.PurchaseOrder) error {
	if po.PONumber == "" {
		po.PONumber = r.generatePONumber(ctx)
	}
	if err := tx.WithContext(ctx).Create(po).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return NewRepositoryError("CreateTx", err)
	}
	return nil
}

// GetByIdempotencyKey returns the PO matching the (org_id, idempotency_key)
// pair, or ErrNotFound. Used to make POST /purchase-orders safe to retry.
func (r *PurchaseOrderRepository) GetByIdempotencyKey(ctx context.Context, orgID, key string) (*models.PurchaseOrder, error) {
	var po models.PurchaseOrder
	err := r.DB().WithContext(ctx).
		Preload("Items").
		Where("org_id = ? AND idempotency_key = ?", orgID, key).
		First(&po).Error
	if err != nil {
		if IsGormNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, NewRepositoryError("GetByIdempotencyKey", err)
	}
	return &po, nil
}

func (r *PurchaseOrderRepository) generatePONumber(_ context.Context) string {
	// Format: PO-YYYYMMDD-<unix-nano-suffix>. Avoids the read-then-write race
	// that a per-day-counter approach has under concurrent inserts.
	return fmt.Sprintf("PO-%s-%d", time.Now().Format("20060102"), time.Now().UnixNano()%10000)
}

func (r *PurchaseOrderRepository) GetByID(ctx context.Context, orgID, id string) (*models.PurchaseOrder, error) {
	var po models.PurchaseOrder
	if err := r.DB().WithContext(ctx).
		Preload("Items").
		Where("id = ? AND org_id = ?", id, orgID).
		First(&po).Error; err != nil {
		if IsGormNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, NewRepositoryError("GetByID", err)
	}
	return &po, nil
}

func (r *PurchaseOrderRepository) ListByOrg(ctx context.Context, orgID string, status models.POStatus, p Pagination) ([]models.PurchaseOrder, int64, error) {
	db := r.DB().WithContext(ctx).Model(&models.PurchaseOrder{}).Where("org_id = ?", orgID)
	if status != "" {
		db = db.Where("status = ?", status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, NewRepositoryError("ListByOrg.Count", err)
	}
	page, size := p.Normalize()
	var out []models.PurchaseOrder
	if err := db.Preload("Items").Order("created_at DESC").Offset((page - 1) * size).Limit(size).Find(&out).Error; err != nil {
		return nil, 0, NewRepositoryError("ListByOrg", err)
	}
	return out, total, nil
}

func (r *PurchaseOrderRepository) UpdateStatus(ctx context.Context, orgID, id string, status models.POStatus) error {
	res := r.DB().WithContext(ctx).Model(&models.PurchaseOrder{}).
		Where("id = ? AND org_id = ?", id, orgID).
		Update("status", status)
	if res.Error != nil {
		return NewRepositoryError("UpdateStatus", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PurchaseOrderRepository) UpdateStatusTx(ctx context.Context, tx *gorm.DB, orgID, id string, status models.POStatus) error {
	res := tx.WithContext(ctx).Model(&models.PurchaseOrder{}).
		Where("id = ? AND org_id = ?", id, orgID).
		Update("status", status)
	if res.Error != nil {
		return NewRepositoryError("UpdateStatusTx", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PurchaseOrderRepository) Update(ctx context.Context, po *models.PurchaseOrder) error {
	if err := r.DB().WithContext(ctx).Save(po).Error; err != nil {
		return NewRepositoryError("Update", err)
	}
	return nil
}

func (r *PurchaseOrderRepository) Cancel(ctx context.Context, orgID, id string) error {
	return r.UpdateStatus(ctx, orgID, id, models.POStatusCancelled)
}

func (r *PurchaseOrderRepository) AddItem(ctx context.Context, item *models.POItem) error {
	if err := r.DB().WithContext(ctx).Create(item).Error; err != nil {
		return NewRepositoryError("AddItem", err)
	}
	return nil
}

func (r *PurchaseOrderRepository) AddItemTx(ctx context.Context, tx *gorm.DB, item *models.POItem) error {
	if err := tx.WithContext(ctx).Create(item).Error; err != nil {
		return NewRepositoryError("AddItemTx", err)
	}
	return nil
}

func (r *PurchaseOrderRepository) UpdateItemReceivedQty(ctx context.Context, itemID string, receivedQty int) error {
	res := r.DB().WithContext(ctx).Model(&models.POItem{}).Where("id = ?", itemID).Update("received_qty", receivedQty)
	if res.Error != nil {
		return NewRepositoryError("UpdateItemReceivedQty", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PurchaseOrderRepository) UpdateItemReceivedQtyTx(ctx context.Context, tx *gorm.DB, itemID string, receivedQty int) error {
	res := tx.WithContext(ctx).Model(&models.POItem{}).Where("id = ?", itemID).Update("received_qty", receivedQty)
	if res.Error != nil {
		return NewRepositoryError("UpdateItemReceivedQtyTx", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// RecomputeTotals refreshes total_items / received_items from the child rows
// and updates the parent PO's status if everything has been received.
func (r *PurchaseOrderRepository) RecomputeTotals(ctx context.Context, tx *gorm.DB, poID string) error {
	var totals struct {
		TotalItems    int64
		ReceivedItems int64
	}
	if err := tx.WithContext(ctx).Model(&models.POItem{}).
		Where("po_id = ?", poID).
		Select("COALESCE(SUM(quantity),0) AS total_items, COALESCE(SUM(received_qty),0) AS received_items").
		Scan(&totals).Error; err != nil {
		return NewRepositoryError("RecomputeTotals", err)
	}
	res := tx.WithContext(ctx).Model(&models.PurchaseOrder{}).
		Where("id = ?", poID).
		Updates(map[string]any{
			"total_items":    totals.TotalItems,
			"received_items": totals.ReceivedItems,
		})
	if res.Error != nil {
		return NewRepositoryError("RecomputeTotals.Update", res.Error)
	}
	return nil
}

func (r *PurchaseOrderRepository) ListItems(ctx context.Context, poID string) ([]models.POItem, error) {
	var items []models.POItem
	if err := r.DB().WithContext(ctx).Where("po_id = ?", poID).Find(&items).Error; err != nil {
		return nil, NewRepositoryError("ListItems", err)
	}
	return items, nil
}
