package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

// BaseRepository provides common database operations for all repositories.
type BaseRepository struct {
	db *gorm.DB
}

// NewBaseRepository creates a new BaseRepository wrapping the given GORM DB.
func NewBaseRepository(db *gorm.DB) *BaseRepository {
	return &BaseRepository{db: db}
}

// DB returns the underlying GORM DB instance.
func (r *BaseRepository) DB() *gorm.DB {
	return r.db
}

// WithTransaction executes fn within a savepoint transaction.
// If fn returns an error the savepoint is rolled back; otherwise it is committed.
func (r *BaseRepository) WithTransaction(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return r.db.WithContext(ctx).Transaction(fn)
}

// Pagination holds pagination parameters.
type Pagination struct {
	Page     int
	PageSize int
}

// Normalize ensures pagination parameters are within valid bounds.
func (p *Pagination) Normalize() (int, int) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 20
	}
	if p.PageSize > 100 {
		p.PageSize = 100
	}
	return p.Page, p.PageSize
}

// Offset computes the SQL OFFSET for the current page.
func (p *Pagination) Offset() int {
	_, pageSize := p.Normalize()
	return (p.Page - 1) * pageSize
}

// PaginatedResult wraps a paginated query result.
type PaginatedResult[T any] struct {
	Data       []T    `json:"data"`
	Total      int64  `json:"total"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
	TotalPages int64  `json:"total_pages"`
}

// NewPaginatedResult builds a PaginatedResult from items, total count, and page info.
func NewPaginatedResult[T any](items []T, total int64, page, pageSize int) *PaginatedResult[T] {
	pg, ps := page, pageSize
	if pg < 1 {
		pg = 1
	}
	if ps < 1 {
		ps = 20
	}
	totalPages := total / int64(ps)
	if total%int64(ps) != 0 {
		totalPages++
	}
	return &PaginatedResult[T]{
		Data:       items,
		Total:      total,
		Page:       pg,
		PageSize:   ps,
		TotalPages: totalPages,
	}
}

// QueryBuilder provides a fluent interface for building GORM queries.
type QueryBuilder struct {
	db    *gorm.DB
	model interface{}
}

// NewQueryBuilder creates a new QueryBuilder scoped to the given model.
func NewQueryBuilder(db *gorm.DB, model interface{}) *QueryBuilder {
	return &QueryBuilder{db: db, model: model}
}

// Where adds a where clause (column = value).
func (qb *QueryBuilder) Where(col string, value interface{}) *QueryBuilder {
	qb.db = qb.db.Where(col+" = ?", value)
	return qb
}

// WhereIn adds a where IN clause.
func (qb *QueryBuilder) WhereIn(col string, values interface{}) *QueryBuilder {
	qb.db = qb.db.Where(col+" IN ?", values)
	return qb
}

// WhereLike adds a LIKE clause.
func (qb *QueryBuilder) WhereLike(col string, value string) *QueryBuilder {
	qb.db = qb.db.Where(col+" ILIKE ?", "%"+value+"%")
	return qb
}

// OrderBy adds an ORDER BY clause.
func (qb *QueryBuilder) OrderBy(col string) *QueryBuilder {
	qb.db = qb.db.Order(col)
	return qb
}

// Limit sets the LIMIT clause.
func (qb *QueryBuilder) Limit(n int) *QueryBuilder {
	qb.db = qb.db.Limit(n)
	return qb
}

// Offset sets the OFFSET clause.
func (qb *QueryBuilder) Offset(n int) *QueryBuilder {
	qb.db = qb.db.Offset(n)
	return qb
}

// Paginate applies page and pageSize and returns the updated builder.
func (qb *QueryBuilder) Paginate(page, pageSize int) *QueryBuilder {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	qb.db = qb.db.Offset((page - 1) * pageSize).Limit(pageSize)
	return qb
}

// Find executes the query and returns results into dest.
func (qb *QueryBuilder) Find(dest interface{}) *gorm.DB {
	return qb.db.Find(dest)
}

// Count returns the total matching rows.
func (qb *QueryBuilder) Count() (int64, error) {
	var count int64
	err := qb.db.Count(&count).Error
	return count, err
}

// DbPool returns the current db handle (for transactions etc.).
func (qb *QueryBuilder) DbPool() *gorm.DB {
	return qb.db
}

// CountWithFilters counts rows matching the given where clause map.
func (r *BaseRepository) CountWithFilters(ctx context.Context, model interface{}, filters map[string]interface{}) (int64, error) {
	db := r.db.WithContext(ctx).Model(model)
	for col, val := range filters {
		db = db.Where(col+" = ?", val)
	}
	var count int64
	err := db.Count(&count).Error
	return count, err
}

// PgxPool is a backward-compatible alias that resolves to the global pool.
// This lets us keep the constructor signature stable while the migration to
// GORM is in progress.
type PgxPool = pgxpool.Pool