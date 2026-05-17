package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"
	"promptory-backend/internal/models"
)

type ProductRepository struct {
	*BaseRepository
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{NewBaseRepository(db)}
}

// Create enforces plan limit and per-org SKU uniqueness.
func (r *ProductRepository) Create(ctx context.Context, p *models.Product) error {
	orgRepo := NewOrganizationRepository(r.DB())
	if err := orgRepo.CheckProductLimit(ctx, p.OrgID); err != nil {
		return err
	}
	if err := r.DB().WithContext(ctx).Create(p).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return NewRepositoryError("Create", err)
	}
	return nil
}

func (r *ProductRepository) GetByID(ctx context.Context, orgID, id string) (*models.Product, error) {
	var p models.Product
	if err := r.DB().WithContext(ctx).Where("id = ? AND org_id = ?", id, orgID).First(&p).Error; err != nil {
		if IsGormNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, NewRepositoryError("GetByID", err)
	}
	return &p, nil
}

func (r *ProductRepository) GetBySKU(ctx context.Context, orgID, sku string) (*models.Product, error) {
	var p models.Product
	if err := r.DB().WithContext(ctx).Where("sku = ? AND org_id = ?", sku, orgID).First(&p).Error; err != nil {
		if IsGormNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, NewRepositoryError("GetBySKU", err)
	}
	return &p, nil
}

// ProductSearchRequest holds search filters for List/Search.
type ProductSearchRequest struct {
	Query        string // matches name, sku, barcode
	CategoryID   string
	IsSerialized *bool
	IsBundle     *bool
	IsActive     *bool
	Pagination   Pagination
}

// Search returns matching products with pagination + total count.
func (r *ProductRepository) Search(ctx context.Context, orgID string, req ProductSearchRequest) ([]models.Product, int64, error) {
	db := r.DB().WithContext(ctx).Model(&models.Product{}).Where("org_id = ?", orgID)

	if req.Query != "" {
		q := "%" + req.Query + "%"
		db = db.Where("name ILIKE ? OR sku ILIKE ? OR barcode_ean ILIKE ? OR barcode_upc ILIKE ?", q, q, q, q)
	}
	if req.CategoryID != "" {
		db = db.Where("category_id = ?", req.CategoryID)
	}
	if req.IsSerialized != nil {
		db = db.Where("is_serialized = ?", *req.IsSerialized)
	}
	if req.IsBundle != nil {
		db = db.Where("is_bundle = ?", *req.IsBundle)
	}
	if req.IsActive != nil {
		db = db.Where("is_active = ?", *req.IsActive)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, NewRepositoryError("Search.Count", err)
	}

	page, size := req.Pagination.Normalize()
	var out []models.Product
	if err := db.Order("created_at DESC").Offset((page - 1) * size).Limit(size).Find(&out).Error; err != nil {
		return nil, 0, NewRepositoryError("Search", err)
	}
	return out, total, nil
}

// ListByOrg is a convenience wrapper around Search with no filters.
func (r *ProductRepository) ListByOrg(ctx context.Context, orgID string, p Pagination) ([]models.Product, int64, error) {
	return r.Search(ctx, orgID, ProductSearchRequest{Pagination: p})
}

func (r *ProductRepository) Update(ctx context.Context, p *models.Product) error {
	if err := r.DB().WithContext(ctx).Save(p).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return NewRepositoryError("Update", err)
	}
	return nil
}

// Delete soft-deletes (is_active=false). Hard delete via gorm soft delete column
// happens on tx.Delete; this preserves history.
func (r *ProductRepository) Delete(ctx context.Context, orgID, id string) error {
	res := r.DB().WithContext(ctx).Model(&models.Product{}).
		Where("id = ? AND org_id = ?", id, orgID).
		Update("is_active", false)
	if res.Error != nil {
		return NewRepositoryError("Delete", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// CountByOrg used by subscription/plan-limit checks.
func (r *ProductRepository) CountByOrg(ctx context.Context, orgID string) (int64, error) {
	var n int64
	err := r.DB().WithContext(ctx).Model(&models.Product{}).Where("org_id = ? AND is_active = ?", orgID, true).Count(&n).Error
	return n, err
}

// BulkUpsert handles CSV imports — insert new rows, update existing matched by (org_id, sku).
type CSVImportResult struct {
	Inserted int
	Updated  int
	Failed   int
	Errors   []string
}

func (r *ProductRepository) BulkUpsert(ctx context.Context, products []models.Product) CSVImportResult {
	res := CSVImportResult{}
	if len(products) == 0 {
		return res
	}
	for i := range products {
		err := r.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var existing models.Product
			err := tx.Where("org_id = ? AND sku = ?", products[i].OrgID, products[i].SKU).First(&existing).Error
			if err == nil {
				products[i].ID = existing.ID
				if err := tx.Save(&products[i]).Error; err != nil {
					return err
				}
				res.Updated++
				return nil
			}
			if !IsGormNotFound(err) {
				return err
			}
			if err := tx.Create(&products[i]).Error; err != nil {
				return err
			}
			res.Inserted++
			return nil
		})
		if err != nil {
			res.Failed++
			res.Errors = append(res.Errors, "row "+itoa(i+1)+": "+err.Error())
		}
	}
	return res
}

// itoa avoids importing strconv just for one helper.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	negative := n < 0
	if negative {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if negative {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// ParseCSVRowResult is returned by ParseAndValidateCSVRows.
type ParseCSVRowResult struct {
	Row      int
	Product  *models.Product
	HasError bool
	Error    string
}

// ParseAndValidateCSVRows turns CSV maps into ready-to-insert Products.
// Strict requirements: name and sku non-empty. Other fields are best-effort.
func (r *ProductRepository) ParseAndValidateCSVRows(ctx context.Context, orgID string, rows []map[string]string) []ParseCSVRowResult {
	out := make([]ParseCSVRowResult, 0, len(rows))
	seen := map[string]bool{}
	for i, row := range rows {
		rr := ParseCSVRowResult{Row: i + 1}
		name := strings.TrimSpace(row["name"])
		sku := strings.TrimSpace(row["sku"])
		if name == "" {
			rr.HasError = true
			rr.Error = "missing required field: name"
			out = append(out, rr)
			continue
		}
		if sku == "" {
			rr.HasError = true
			rr.Error = "missing required field: sku"
			out = append(out, rr)
			continue
		}
		if seen[sku] {
			rr.HasError = true
			rr.Error = "duplicate sku in import batch: " + sku
			out = append(out, rr)
			continue
		}
		seen[sku] = true

		p := &models.Product{
			OrgID:       orgID,
			Name:        name,
			SKU:         sku,
			IsActive:    true,
			Description: strings.TrimSpace(row["description"]),
			BarcodeEAN:  strings.TrimSpace(row["barcode_ean"]),
			BarcodeUPC:  strings.TrimSpace(row["barcode_upc"]),
			ImageURL:    strings.TrimSpace(row["image_url"]),
		}
		rr.Product = p
		out = append(out, rr)
	}
	return out
}
