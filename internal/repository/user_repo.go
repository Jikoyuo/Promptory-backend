package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"promptory-backend/internal/models"
)

// UserRepository handles user data access.
type UserRepository struct {
	*BaseRepository
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{NewBaseRepository(db)}
}

// BcryptCost is the bcrypt cost factor used for password hashing.
const BcryptCost = 12

// Create inserts a user (ID auto-generated). Returns ErrConflict on dup email.
func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	if err := r.DB().WithContext(ctx).Create(user).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return NewRepositoryError("Create", err)
	}
	return nil
}

// CreateTx inserts within a transaction.
func (r *UserRepository) CreateTx(ctx context.Context, tx *gorm.DB, user *models.User) error {
	if err := tx.WithContext(ctx).Create(user).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return NewRepositoryError("CreateTx", err)
	}
	return nil
}

// CreateWithPassword hashes the password and inserts the user.
func (r *UserRepository) CreateWithPassword(ctx context.Context, user *models.User, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), BcryptCost)
	if err != nil {
		return NewRepositoryError("CreateWithPassword.Hash", err)
	}
	user.PasswordHash = string(hash)
	user.IsActive = true
	return r.Create(ctx, user)
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	var u models.User
	if err := r.DB().WithContext(ctx).Where("id = ?", id).First(&u).Error; err != nil {
		if IsGormNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, NewRepositoryError("GetByID", err)
	}
	return &u, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var u models.User
	if err := r.DB().WithContext(ctx).Where("email = ?", email).First(&u).Error; err != nil {
		if IsGormNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, NewRepositoryError("GetByEmail", err)
	}
	return &u, nil
}

func (r *UserRepository) Update(ctx context.Context, u *models.User) error {
	if err := r.DB().WithContext(ctx).Save(u).Error; err != nil {
		return NewRepositoryError("Update", err)
	}
	return nil
}

func (r *UserRepository) UpdatePassword(ctx context.Context, userID, newPassword string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), BcryptCost)
	if err != nil {
		return NewRepositoryError("UpdatePassword.Hash", err)
	}
	res := r.DB().WithContext(ctx).Model(&models.User{}).Where("id = ?", userID).Update("password_hash", string(hash))
	if res.Error != nil {
		return NewRepositoryError("UpdatePassword", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *UserRepository) UpdateLastLogin(ctx context.Context, userID string) error {
	now := time.Now()
	res := r.DB().WithContext(ctx).Model(&models.User{}).Where("id = ?", userID).Update("last_login_at", now)
	if res.Error != nil {
		return NewRepositoryError("UpdateLastLogin", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *UserRepository) Deactivate(ctx context.Context, userID string) error {
	res := r.DB().WithContext(ctx).Model(&models.User{}).Where("id = ?", userID).Update("is_active", false)
	if res.Error != nil {
		return NewRepositoryError("Deactivate", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// CountByOrg returns the number of active users for an org.
func (r *UserRepository) CountByOrg(ctx context.Context, orgID string) (int64, error) {
	var n int64
	err := r.DB().WithContext(ctx).Model(&models.User{}).Where("org_id = ? AND is_active = ?", orgID, true).Count(&n).Error
	return n, err
}

// ListByOrg paginates users for an org.
func (r *UserRepository) ListByOrg(ctx context.Context, orgID string, p Pagination) ([]models.User, int64, error) {
	db := r.DB().WithContext(ctx).Model(&models.User{}).Where("org_id = ?", orgID)
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, NewRepositoryError("ListByOrg.Count", err)
	}
	page, size := p.Normalize()
	var out []models.User
	if err := db.Order("created_at DESC").Offset((page - 1) * size).Limit(size).Find(&out).Error; err != nil {
		return nil, 0, NewRepositoryError("ListByOrg", err)
	}
	return out, total, nil
}

// VerifyPassword compares a plaintext password against the user's stored hash.
// Returns nil on match, bcrypt.ErrMismatchedHashAndPassword on mismatch.
func (r *UserRepository) VerifyPassword(user *models.User, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
}

// --- shared helpers used by other repos ---

// isUniqueViolation returns true if err looks like a Postgres unique-violation
// (gorm wraps it as ErrDuplicatedKey for known dialects).
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate key value") || strings.Contains(msg, "unique constraint")
}
