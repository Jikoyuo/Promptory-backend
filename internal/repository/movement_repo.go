package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
	"promptory-backend/internal/models"
)

// MovementRepository handles append-only stock movements.
type MovementRepository struct {
	*BaseRepository
}

func NewMovementRepository(db *gorm.DB) *MovementRepository {
	return &MovementRepository{NewBaseRepository(db)}
}

// StockMovementRepository is an alias kept for older callers (services pkg).
type StockMovementRepository = MovementRepository

func NewStockMovementRepository(db *gorm.DB) *StockMovementRepository {
	return NewMovementRepository(db)
}

func (r *MovementRepository) Create(ctx context.Context, m *models.StockMovement) error {
	if err := r.DB().WithContext(ctx).Create(m).Error; err != nil {
		return NewRepositoryError("Create", err)
	}
	return nil
}

func (r *MovementRepository) CreateTx(ctx context.Context, tx *gorm.DB, m *models.StockMovement) error {
	if err := tx.WithContext(ctx).Create(m).Error; err != nil {
		return NewRepositoryError("CreateTx", err)
	}
	return nil
}

func (r *MovementRepository) GetByID(ctx context.Context, orgID, id string) (*models.StockMovement, error) {
	var m models.StockMovement
	if err := r.DB().WithContext(ctx).Where("id = ? AND org_id = ?", id, orgID).First(&m).Error; err != nil {
		if IsGormNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, NewRepositoryError("GetByID", err)
	}
	return &m, nil
}

type MovementSearchRequest struct {
	OrgID       string
	ProductID   string
	WarehouseID string
	Type        models.MovementType
	StartDate   time.Time
	EndDate     time.Time
	Pagination  Pagination
}

func (r *MovementRepository) Search(ctx context.Context, req MovementSearchRequest) ([]models.StockMovement, int64, error) {
	db := r.DB().WithContext(ctx).Model(&models.StockMovement{}).Where("org_id = ?", req.OrgID)
	if req.ProductID != "" {
		db = db.Where("product_id = ?", req.ProductID)
	}
	if req.WarehouseID != "" {
		db = db.Where("warehouse_id = ?", req.WarehouseID)
	}
	if req.Type != "" {
		db = db.Where("type = ?", req.Type)
	}
	if !req.StartDate.IsZero() {
		db = db.Where("created_at >= ?", req.StartDate)
	}
	if !req.EndDate.IsZero() {
		db = db.Where("created_at <= ?", req.EndDate)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, NewRepositoryError("Search.Count", err)
	}

	page, size := req.Pagination.Normalize()
	var out []models.StockMovement
	if err := db.Order("created_at DESC").Offset((page - 1) * size).Limit(size).Find(&out).Error; err != nil {
		return nil, 0, NewRepositoryError("Search", err)
	}
	return out, total, nil
}

func (r *MovementRepository) ListByProduct(ctx context.Context, orgID, productID string, p Pagination) ([]models.StockMovement, int64, error) {
	return r.Search(ctx, MovementSearchRequest{OrgID: orgID, ProductID: productID, Pagination: p})
}

func (r *MovementRepository) ListByReference(ctx context.Context, orgID, refType, refID string) ([]models.StockMovement, error) {
	var out []models.StockMovement
	err := r.DB().WithContext(ctx).
		Where("org_id = ? AND reference_type = ? AND reference_id = ?", orgID, refType, refID).
		Order("created_at ASC").
		Find(&out).Error
	if err != nil {
		return nil, NewRepositoryError("ListByReference", err)
	}
	return out, nil
}

// MovementSummary aggregates totals over a date range.
type MovementSummary struct {
	TotalIn      int64 `json:"total_in"`
	TotalOut     int64 `json:"total_out"`
	MovementsIn  int64 `json:"movements_in"`
	MovementsOut int64 `json:"movements_out"`
}

func (r *MovementRepository) Summary(ctx context.Context, orgID string, start, end time.Time) (*MovementSummary, error) {
	var s MovementSummary
	err := r.DB().WithContext(ctx).
		Model(&models.StockMovement{}).
		Select(`
			COALESCE(SUM(CASE WHEN type = 'in' THEN quantity ELSE 0 END), 0) AS total_in,
			COALESCE(SUM(CASE WHEN type = 'out' THEN quantity ELSE 0 END), 0) AS total_out,
			COALESCE(SUM(CASE WHEN type = 'in' THEN 1 ELSE 0 END), 0) AS movements_in,
			COALESCE(SUM(CASE WHEN type = 'out' THEN 1 ELSE 0 END), 0) AS movements_out
		`).
		Where("org_id = ? AND created_at >= ? AND created_at <= ?", orgID, start, end).
		Scan(&s).Error
	if err != nil {
		return nil, NewRepositoryError("Summary", err)
	}
	return &s, nil
}
