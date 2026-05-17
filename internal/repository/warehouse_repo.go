package repository

import (
	"context"

	"gorm.io/gorm"
	"promptory-backend/internal/models"
)

type WarehouseRepository struct {
	*BaseRepository
}

func NewWarehouseRepository(db *gorm.DB) *WarehouseRepository {
	return &WarehouseRepository{NewBaseRepository(db)}
}

// Create enforces plan limit then inserts. Caller can short-circuit via
// CountByOrg + OrganizationRepository.GetSubscriptionInfo instead, but this
// keeps the check atomic-ish at the repo layer.
func (r *WarehouseRepository) Create(ctx context.Context, w *models.Warehouse) error {
	orgRepo := NewOrganizationRepository(r.DB())
	if err := orgRepo.CheckWarehouseLimit(ctx, w.OrgID); err != nil {
		return err
	}
	if err := r.DB().WithContext(ctx).Create(w).Error; err != nil {
		return NewRepositoryError("Create", err)
	}
	return nil
}

func (r *WarehouseRepository) GetByID(ctx context.Context, orgID, id string) (*models.Warehouse, error) {
	var w models.Warehouse
	if err := r.DB().WithContext(ctx).Where("id = ? AND org_id = ?", id, orgID).First(&w).Error; err != nil {
		if IsGormNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, NewRepositoryError("GetByID", err)
	}
	return &w, nil
}

func (r *WarehouseRepository) ListByOrg(ctx context.Context, orgID string, p Pagination) ([]models.Warehouse, int64, error) {
	db := r.DB().WithContext(ctx).Model(&models.Warehouse{}).Where("org_id = ?", orgID)
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, NewRepositoryError("ListByOrg.Count", err)
	}
	page, size := p.Normalize()
	var out []models.Warehouse
	if err := db.Order("created_at DESC").Offset((page - 1) * size).Limit(size).Find(&out).Error; err != nil {
		return nil, 0, NewRepositoryError("ListByOrg", err)
	}
	return out, total, nil
}

func (r *WarehouseRepository) Update(ctx context.Context, w *models.Warehouse) error {
	if err := r.DB().WithContext(ctx).Save(w).Error; err != nil {
		return NewRepositoryError("Update", err)
	}
	return nil
}

func (r *WarehouseRepository) Delete(ctx context.Context, orgID, id string) error {
	res := r.DB().WithContext(ctx).Where("id = ? AND org_id = ?", id, orgID).Delete(&models.Warehouse{})
	if res.Error != nil {
		return NewRepositoryError("Delete", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *WarehouseRepository) CountByOrg(ctx context.Context, orgID string) (int64, error) {
	var n int64
	err := r.DB().WithContext(ctx).Model(&models.Warehouse{}).Where("org_id = ?", orgID).Count(&n).Error
	return n, err
}

// --- Zones ---

func (r *WarehouseRepository) CreateZone(ctx context.Context, z *models.WarehouseZone) error {
	if err := r.DB().WithContext(ctx).Create(z).Error; err != nil {
		return NewRepositoryError("CreateZone", err)
	}
	return nil
}

func (r *WarehouseRepository) ListZones(ctx context.Context, warehouseID string) ([]models.WarehouseZone, error) {
	var zones []models.WarehouseZone
	if err := r.DB().WithContext(ctx).Where("warehouse_id = ?", warehouseID).Order("name").Find(&zones).Error; err != nil {
		return nil, NewRepositoryError("ListZones", err)
	}
	return zones, nil
}

// CheckWarehouseLimit is a passthrough kept for callers that want repo-level
// access. Delegates to OrganizationRepository.
func (r *WarehouseRepository) CheckWarehouseLimit(ctx context.Context, orgID string) error {
	return NewOrganizationRepository(r.DB()).CheckWarehouseLimit(ctx, orgID)
}
