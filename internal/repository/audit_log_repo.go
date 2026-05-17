package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
	"promptory-backend/internal/models"
)

// AuditLogRepository handles immutable audit log data access.
type AuditLogRepository struct {
	*BaseRepository
}

// NewAuditLogRepository creates an AuditLogRepository.
func NewAuditLogRepository(db *gorm.DB) *AuditLogRepository {
	return &AuditLogRepository{NewBaseRepository(db)}
}

// CreateAuditLog creates a new immutable audit log entry (append-only).
func (r *AuditLogRepository) CreateAuditLog(ctx context.Context, log *models.AuditLog) error {
	if err := r.DB().WithContext(ctx).Create(log).Error; err != nil {
		return NewRepositoryError("CreateAuditLog", err)
	}
	return nil
}

// CreateAuditLogTx creates an audit log entry within an existing transaction.
func (r *AuditLogRepository) CreateAuditLogTx(ctx context.Context, tx *gorm.DB, log *models.AuditLog) error {
	if err := tx.Create(log).Error; err != nil {
		return NewRepositoryError("CreateAuditLogTx", err)
	}
	return nil
}

// GetAuditLogs retrieves audit log entries with optional filters and pagination.
// Supports filtering by entity_type, entity_id, user_id, action, and date range.
func (r *AuditLogRepository) GetAuditLogs(ctx context.Context, req AuditLogRequest) ([]models.AuditLog, int64, error) {
	db := r.DB().WithContext(ctx).Model(&models.AuditLog{}).
		Where("org_id = ?", req.OrgID)

	if req.EntityType != "" {
		db = db.Where("entity_type = ?", req.EntityType)
	}
	if req.EntityID > 0 {
		db = db.Where("entity_id = ?", req.EntityID)
	}
	if req.UserID > 0 {
		db = db.Where("user_id = ?", req.UserID)
	}
	if req.Action != "" {
		db = db.Where("action = ?", req.Action)
	}
	if !req.StartDate.IsZero() {
		db = db.Where("created_at >= ?", req.StartDate)
	}
	if !req.EndDate.IsZero() {
		db = db.Where("created_at <= ?", req.EndDate)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, NewRepositoryError("GetAuditLogs.Count", err)
	}

	page, pageSize := req.Pagination.Normalize()
	var logs []models.AuditLog
	if err := db.Preload("User").
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&logs).Error; err != nil {
		return nil, 0, NewRepositoryError("GetAuditLogs", err)
	}
	return logs, total, nil
}

// AuditLogRequest holds filter parameters for audit log queries.
type AuditLogRequest struct {
	OrgID      uint
	EntityType string
	EntityID  uint
	UserID    uint
	Action    string
	StartDate time.Time
	EndDate   time.Time
	Pagination Pagination
}

// GetByEntityID retrieves the audit trail for a specific entity.
func (r *AuditLogRepository) GetByEntityID(ctx context.Context, orgID uint, entityType string, entityID uint) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	if err := r.DB().WithContext(ctx).
		Where("org_id = ? AND entity_type = ? AND entity_id = ?", orgID, entityType, entityID).
		Order("created_at DESC").
		Find(&logs).Error; err != nil {
		return nil, NewRepositoryError("GetByEntityID", err)
	}
	return logs, nil
}

// GetByUserID retrieves all audit logs for a specific user.
func (r *AuditLogRepository) GetByUserID(ctx context.Context, orgID uint, userID uint, pagination Pagination) ([]models.AuditLog, int64, error) {
	db := r.DB().WithContext(ctx).Model(&models.AuditLog{}).
		Where("org_id = ? AND user_id = ?", orgID, userID)

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, NewRepositoryError("GetByUserID.Count", err)
	}

	page, pageSize := pagination.Normalize()
	var logs []models.AuditLog
	if err := db.Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&logs).Error; err != nil {
		return nil, 0, NewRepositoryError("GetByUserID", err)
	}
	return logs, total, nil
}

// GetRecent retrieves the most recent N audit log entries for an org.
func (r *AuditLogRepository) GetRecent(ctx context.Context, orgID uint, limit int) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	if err := r.DB().WithContext(ctx).
		Where("org_id = ?", orgID).
		Preload("User").
		Order("created_at DESC").
		Limit(limit).
		Find(&logs).Error; err != nil {
		return nil, NewRepositoryError("GetRecent", err)
	}
	return logs, nil
}

// AuditDiff computes a simple diff between old and new values as a map.
// Returns a map of field names to [oldValue, newValue] pairs.
func AuditDiff(oldVals, newVals map[string]interface{}) map[string][]interface{} {
	diff := make(map[string][]interface{})

	for key, newVal := range newVals {
		oldVal, exists := oldVals[key]
		if !exists || oldVal != newVal {
			diff[key] = []interface{}{oldVal, newVal}
		}
	}

	// Also capture fields that were removed
	for key, oldVal := range oldVals {
		if _, exists := newVals[key]; !exists {
			diff[key] = []interface{}{oldVal, nil}
		}
	}

	return diff
}