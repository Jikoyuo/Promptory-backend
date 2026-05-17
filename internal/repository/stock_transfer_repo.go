package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"promptory-backend/internal/models"
)

// StockTransferRepository handles inter-warehouse stock transfer data access.
type StockTransferRepository struct {
	*BaseRepository
}

// NewStockTransferRepository creates a StockTransferRepository.
func NewStockTransferRepository(db *gorm.DB) *StockTransferRepository {
	return &StockTransferRepository{NewBaseRepository(db)}
}

// Create creates a new stock transfer with auto-generated transfer number.
func (r *StockTransferRepository) Create(ctx context.Context, transfer *models.StockTransfer) error {
	transfer.TransferNumber = r.generateTransferNumber(ctx)
	if err := r.DB().WithContext(ctx).Create(transfer).Error; err != nil {
		return NewRepositoryError("Create", err)
	}
	return nil
}

// CreateTx creates a stock transfer within an existing transaction.
func (r *StockTransferRepository) CreateTx(ctx context.Context, tx *gorm.DB, transfer *models.StockTransfer) error {
	if transfer.TransferNumber == "" {
		transfer.TransferNumber = r.generateTransferNumber(ctx)
	}
	if err := tx.Create(transfer).Error; err != nil {
		return NewRepositoryError("CreateTx", err)
	}
	return nil
}

// generateTransferNumber generates a unique transfer number: TR-YYYYMMDD-NNNN.
func (r *StockTransferRepository) generateTransferNumber(ctx context.Context) string {
	prefix := "TR-" + time.Now().Format("20060102") + "-"
	var count int64

	r.DB().WithContext(ctx).Model(&models.StockTransfer{}).
		Where("transfer_number LIKE ?", prefix+"%").
		Count(&count)

	return fmt.Sprintf("%s%04d", prefix, count+1)
}

// GetByID retrieves a stock transfer by ID with org_id filtering.
func (r *StockTransferRepository) GetByID(ctx context.Context, orgID uint, id uint) (*models.StockTransfer, error) {
	var transfer models.StockTransfer
	if err := r.DB().WithContext(ctx).
		Preload("Items").
		Where("id = ? AND org_id = ?", id, orgID).
		First(&transfer).Error; err != nil {
		if IsGormNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, NewRepositoryError("GetByID", err)
	}
	return &transfer, nil
}

// GetAllByOrg retrieves all stock transfers for an org with pagination.
func (r *StockTransferRepository) GetAllByOrg(ctx context.Context, orgID uint, pagination Pagination) ([]models.StockTransfer, int64, error) {
	db := r.DB().WithContext(ctx).Model(&models.StockTransfer{}).
		Where("org_id = ?", orgID)

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, NewRepositoryError("GetAllByOrg.Count", err)
	}

	page, pageSize := pagination.Normalize()
	var transfers []models.StockTransfer
	if err := db.Preload("Items").
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&transfers).Error; err != nil {
		return nil, 0, NewRepositoryError("GetAllByOrg", err)
	}
	return transfers, total, nil
}

// GetActiveTransfers retrieves all transfers with status draft, in_transit, or partial.
func (r *StockTransferRepository) GetActiveTransfers(ctx context.Context, orgID uint, pagination Pagination) ([]models.StockTransfer, int64, error) {
	db := r.DB().WithContext(ctx).Model(&models.StockTransfer{}).
		Where("org_id = ? AND status IN ?", orgID, []models.TransferStatus{
			models.TransferStatusDraft,
			models.TransferStatusInTransit,
			models.TransferStatusPartial,
		})

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, NewRepositoryError("GetActiveTransfers.Count", err)
	}

	page, pageSize := pagination.Normalize()
	var transfers []models.StockTransfer
	if err := db.Preload("Items").
		Order("created_at ASC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&transfers).Error; err != nil {
		return nil, 0, NewRepositoryError("GetActiveTransfers", err)
	}
	return transfers, total, nil
}

// UpdateStatus updates the status of a stock transfer.
func (r *StockTransferRepository) UpdateStatus(ctx context.Context, orgID uint, id uint, status models.TransferStatus) error {
	result := r.DB().WithContext(ctx).Model(&models.StockTransfer{}).
		Where("id = ? AND org_id = ?", id, orgID).
		Update("status", status)
	if result.Error != nil {
		return NewRepositoryError("UpdateStatus", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpdateStatusTx updates transfer status within a transaction.
func (r *StockTransferRepository) UpdateStatusTx(ctx context.Context, tx *gorm.DB, orgID uint, id uint, status models.TransferStatus) error {
	result := tx.Model(&models.StockTransfer{}).
		Where("id = ? AND org_id = ?", id, orgID).
		Update("status", status)
	if result.Error != nil {
		return NewRepositoryError("UpdateStatusTx", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// Update updates an existing stock transfer.
func (r *StockTransferRepository) Update(ctx context.Context, transfer *models.StockTransfer) error {
	if err := r.DB().WithContext(ctx).Save(transfer).Error; err != nil {
		return NewRepositoryError("Update", err)
	}
	return nil
}

// Delete soft-deletes a transfer by setting status to cancelled.
func (r *StockTransferRepository) Delete(ctx context.Context, orgID uint, id uint) error {
	return r.UpdateStatus(ctx, orgID, id, models.TransferStatusCancelled)
}

// AddItem adds a line item to a stock transfer.
func (r *StockTransferRepository) AddItem(ctx context.Context, item *models.TransferItem) error {
	if err := r.DB().WithContext(ctx).Create(item).Error; err != nil {
		return NewRepositoryError("AddItem", err)
	}
	return nil
}

// AddItemTx adds a transfer item within a transaction.
func (r *StockTransferRepository) AddItemTx(ctx context.Context, tx *gorm.DB, item *models.TransferItem) error {
	if err := tx.Create(item).Error; err != nil {
		return NewRepositoryError("AddItemTx", err)
	}
	return nil
}

// UpdateItemReceivedQty updates the received quantity for a transfer item.
func (r *StockTransferRepository) UpdateItemReceivedQty(ctx context.Context, itemID uint, receivedQty int) error {
	result := r.DB().WithContext(ctx).Model(&models.TransferItem{}).
		Where("id = ?", itemID).
		Update("received_qty", receivedQty)
	if result.Error != nil {
		return NewRepositoryError("UpdateItemReceivedQty", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpdateItemReceivedQtyTx updates transfer item received quantity within a transaction.
func (r *StockTransferRepository) UpdateItemReceivedQtyTx(ctx context.Context, tx *gorm.DB, itemID uint, receivedQty int) error {
	result := tx.Model(&models.TransferItem{}).
		Where("id = ?", itemID).
		Update("received_qty", receivedQty)
	if result.Error != nil {
		return NewRepositoryError("UpdateItemReceivedQtyTx", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// GetTransferItems retrieves all line items for a transfer.
func (r *StockTransferRepository) GetTransferItems(ctx context.Context, transferID uint) ([]models.TransferItem, error) {
	var items []models.TransferItem
	if err := r.DB().WithContext(ctx).
		Preload("Product").
		Where("transfer_id = ?", transferID).
		Find(&items).Error; err != nil {
		return nil, NewRepositoryError("GetTransferItems", err)
	}
	return items, nil
}