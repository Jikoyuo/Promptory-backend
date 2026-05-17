package repository

import (
	"context"

	"gorm.io/gorm"
	"promptory-backend/internal/models"
)

// SerialNumberRepository handles serial number data access.
type SerialNumberRepository struct {
	*BaseRepository
}

// NewSerialNumberRepository creates a SerialNumberRepository.
func NewSerialNumberRepository(db *gorm.DB) *SerialNumberRepository {
	return &SerialNumberRepository{NewBaseRepository(db)}
}

// Create creates a new serial number record.
func (r *SerialNumberRepository) Create(ctx context.Context, sn *models.SerialNumber) error {
	if err := r.DB().WithContext(ctx).Create(sn).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return NewRepositoryError("Create", err)
	}
	return nil
}

// CreateTx creates a serial number within an existing transaction.
func (r *SerialNumberRepository) CreateTx(ctx context.Context, tx *gorm.DB, sn *models.SerialNumber) error {
	if err := tx.Create(sn).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return NewRepositoryError("CreateTx", err)
	}
	return nil
}

// GetByID retrieves a serial number by ID with org_id filtering.
func (r *SerialNumberRepository) GetByID(ctx context.Context, orgID uint, id uint) (*models.SerialNumber, error) {
	var sn models.SerialNumber
	if err := r.DB().WithContext(ctx).
		Where("id = ? AND org_id = ?", id, orgID).
		First(&sn).Error; err != nil {
		if IsGormNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, NewRepositoryError("GetByID", err)
	}
	return &sn, nil
}

// GetBySerial retrieves a serial number record by its serial string.
func (r *SerialNumberRepository) GetBySerial(ctx context.Context, orgID uint, serial string) (*models.SerialNumber, error) {
	var sn models.SerialNumber
	if err := r.DB().WithContext(ctx).
		Where("serial = ? AND org_id = ?", serial, orgID).
		First(&sn).Error; err != nil {
		if IsGormNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, NewRepositoryError("GetBySerial", err)
	}
	return &sn, nil
}

// GetSerialsByProduct retrieves all serial numbers for a given product.
func (r *SerialNumberRepository) GetSerialsByProduct(ctx context.Context, orgID uint, productID uint, pagination Pagination) ([]models.SerialNumber, int64, error) {
	db := r.DB().WithContext(ctx).Model(&models.SerialNumber{}).
		Where("org_id = ? AND product_id = ?", orgID, productID)

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, NewRepositoryError("GetSerialsByProduct.Count", err)
	}

	page, pageSize := pagination.Normalize()
	var serials []models.SerialNumber
	if err := db.Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&serials).Error; err != nil {
		return nil, 0, NewRepositoryError("GetSerialsByProduct", err)
	}
	return serials, total, nil
}

// GetAvailableSerials retrieves all available (unsold) serial numbers for a product.
func (r *SerialNumberRepository) GetAvailableSerials(ctx context.Context, orgID uint, productID uint) ([]models.SerialNumber, error) {
	var serials []models.SerialNumber
	if err := r.DB().WithContext(ctx).
		Where("org_id = ? AND product_id = ? AND status = 'available'", orgID, productID).
		Order("created_at ASC").
		Find(&serials).Error; err != nil {
		return nil, NewRepositoryError("GetAvailableSerials", err)
	}
	return serials, nil
}

// UpdateStatus updates the status of a serial number.
func (r *SerialNumberRepository) UpdateStatus(ctx context.Context, orgID uint, id uint, status string) error {
	result := r.DB().WithContext(ctx).Model(&models.SerialNumber{}).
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

// UpdateStatusTx updates a serial number status within a transaction.
func (r *SerialNumberRepository) UpdateStatusTx(ctx context.Context, tx *gorm.DB, orgID uint, id uint, status string) error {
	result := tx.Model(&models.SerialNumber{}).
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

// CheckDuplicate returns the existing serial number record if a duplicate is found.
func (r *SerialNumberRepository) CheckDuplicate(ctx context.Context, orgID uint, serial string) (*models.SerialNumber, bool, error) {
	var sn models.SerialNumber
	if err := r.DB().WithContext(ctx).
		Where("serial = ? AND org_id = ?", serial, orgID).
		First(&sn).Error; err != nil {
		if IsGormNotFound(err) {
			return nil, false, nil
		}
		return nil, false, NewRepositoryError("CheckDuplicate", err)
	}
	return &sn, true, nil
}

// BulkCreate creates multiple serial numbers within a transaction.
// EC-4: Duplicate serial number entry — returns ErrConflict if any serial is duplicated.
func (r *SerialNumberRepository) BulkCreate(ctx context.Context, serials []models.SerialNumber) (int, error) {
	if len(serials) == 0 {
		return 0, nil
	}

	created := 0
	err := r.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range serials {
			if err := tx.Create(&serials[i]).Error; err != nil {
				if isUniqueViolation(err) {
					return ErrConflict
				}
				return NewRepositoryError("BulkCreate", err)
			}
			created++
		}
		return nil
	})
	if err != nil {
		return created, err
	}
	return created, nil
}

// CountByProduct returns the total number of serial numbers for a product.
func (r *SerialNumberRepository) CountByProduct(ctx context.Context, orgID uint, productID uint) (int64, error) {
	var count int64
	err := r.DB().WithContext(ctx).Model(&models.SerialNumber{}).
		Where("org_id = ? AND product_id = ?", orgID, productID).
		Count(&count).Error
	return count, err
}

// CountByProductAndStatus returns the count of serials with the given status.
func (r *SerialNumberRepository) CountByProductAndStatus(ctx context.Context, orgID uint, productID uint, status string) (int64, error) {
	var count int64
	err := r.DB().WithContext(ctx).Model(&models.SerialNumber{}).
		Where("org_id = ? AND product_id = ? AND status = ?", orgID, productID, status).
		Count(&count).Error
	return count, err
}