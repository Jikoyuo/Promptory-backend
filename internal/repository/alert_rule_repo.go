package repository

import (
	"context"

	"gorm.io/gorm"
	"promptory-backend/internal/models"
)

// AlertRuleRepository handles alert rule data access.
type AlertRuleRepository struct {
	*BaseRepository
}

// NewAlertRuleRepository creates an AlertRuleRepository.
func NewAlertRuleRepository(db *gorm.DB) *AlertRuleRepository {
	return &AlertRuleRepository{NewBaseRepository(db)}
}

// Create creates a new alert rule.
func (r *AlertRuleRepository) Create(ctx context.Context, rule *models.AlertRule) error {
	if err := r.DB().WithContext(ctx).Create(rule).Error; err != nil {
		return NewRepositoryError("Create", err)
	}
	return nil
}

// GetByID retrieves an alert rule by ID with org_id filtering.
func (r *AlertRuleRepository) GetByID(ctx context.Context, orgID uint, id uint) (*models.AlertRule, error) {
	var rule models.AlertRule
	if err := r.DB().WithContext(ctx).
		Where("id = ? AND org_id = ?", id, orgID).
		First(&rule).Error; err != nil {
		if IsGormNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, NewRepositoryError("GetByID", err)
	}
	return &rule, nil
}

// GetAllByOrg retrieves all alert rules for an organization.
func (r *AlertRuleRepository) GetAllByOrg(ctx context.Context, orgID uint, pagination Pagination) ([]models.AlertRule, int64, error) {
	db := r.DB().WithContext(ctx).Model(&models.AlertRule{}).
		Where("org_id = ?", orgID)

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, NewRepositoryError("GetAllByOrg.Count", err)
	}

	page, pageSize := pagination.Normalize()
	var rules []models.AlertRule
	if err := db.Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&rules).Error; err != nil {
		return nil, 0, NewRepositoryError("GetAllByOrg", err)
	}
	return rules, total, nil
}

// GetActiveRulesByProduct retrieves all active rules for a specific product (including global rules with null product_id).
func (r *AlertRuleRepository) GetActiveRulesByProduct(ctx context.Context, orgID uint, productID uint) ([]models.AlertRule, error) {
	var rules []models.AlertRule
	err := r.DB().WithContext(ctx).
		Where("org_id = ? AND is_active = ? AND (product_id = ? OR product_id IS NULL)", orgID, true, productID).
		Find(&rules).Error

	if err != nil {
		return nil, NewRepositoryError("GetActiveRulesByProduct", err)
	}
	return rules, nil
}

// GetActiveRulesByWarehouse retrieves all active rules for a specific warehouse.
func (r *AlertRuleRepository) GetActiveRulesByWarehouse(ctx context.Context, orgID uint, warehouseID uint) ([]models.AlertRule, error) {
	var rules []models.AlertRule
	err := r.DB().WithContext(ctx).
		Where("org_id = ? AND is_active = ? AND (warehouse_id = ? OR warehouse_id IS NULL)", orgID, true, warehouseID).
		Find(&rules).Error

	if err != nil {
		return nil, NewRepositoryError("GetActiveRulesByWarehouse", err)
	}
	return rules, nil
}

// GetAllActive retrieves all active alert rules for an organization.
func (r *AlertRuleRepository) GetAllActive(ctx context.Context, orgID uint) ([]models.AlertRule, error) {
	var rules []models.AlertRule
	if err := r.DB().WithContext(ctx).
		Where("org_id = ? AND is_active = ?", orgID, true).
		Find(&rules).Error; err != nil {
		return nil, NewRepositoryError("GetAllActive", err)
	}
	return rules, nil
}

// Update updates an existing alert rule.
func (r *AlertRuleRepository) Update(ctx context.Context, rule *models.AlertRule) error {
	if err := r.DB().WithContext(ctx).Save(rule).Error; err != nil {
		return NewRepositoryError("Update", err)
	}
	return nil
}

// Delete removes an alert rule (hard delete).
func (r *AlertRuleRepository) Delete(ctx context.Context, orgID uint, id uint) error {
	result := r.DB().WithContext(ctx).
		Where("id = ? AND org_id = ?", id, orgID).
		Delete(&models.AlertRule{})
	if result.Error != nil {
		return NewRepositoryError("Delete", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// ToggleActive activates or deactivates an alert rule.
func (r *AlertRuleRepository) ToggleActive(ctx context.Context, orgID uint, id uint, active bool) error {
	result := r.DB().WithContext(ctx).Model(&models.AlertRule{}).
		Where("id = ? AND org_id = ?", id, orgID).
		Update("is_active", active)
	if result.Error != nil {
		return NewRepositoryError("ToggleActive", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// GetGlobalRules retrieves all active global rules (no product_id or warehouse_id) for an org.
func (r *AlertRuleRepository) GetGlobalRules(ctx context.Context, orgID uint) ([]models.AlertRule, error) {
	var rules []models.AlertRule
	if err := r.DB().WithContext(ctx).
		Where("org_id = ? AND is_active = ? AND product_id IS NULL", orgID, true).
		Find(&rules).Error; err != nil {
		return nil, NewRepositoryError("GetGlobalRules", err)
	}
	return rules, nil
}