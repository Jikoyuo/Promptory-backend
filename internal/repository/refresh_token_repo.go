package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
	"promptory-backend/internal/models"
)

// RefreshTokenRepository manages refresh tokens for JWT rotation.
// Tokens are stored as a SHA-256 hash (TokenHash) — the original is never
// persisted, so a database leak doesn't expose live credentials.
type RefreshTokenRepository struct {
	*BaseRepository
}

func NewRefreshTokenRepository(db *gorm.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{NewBaseRepository(db)}
}

// Create inserts a new refresh token row.
func (r *RefreshTokenRepository) Create(ctx context.Context, t *models.RefreshToken) error {
	if err := r.DB().WithContext(ctx).Create(t).Error; err != nil {
		return NewRepositoryError("Create", err)
	}
	return nil
}

// GetByTokenHash returns the non-expired token matching the hash, or ErrNotFound.
func (r *RefreshTokenRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*models.RefreshToken, error) {
	var t models.RefreshToken
	err := r.DB().WithContext(ctx).
		Where("token_hash = ? AND expires_at > ?", tokenHash, time.Now()).
		First(&t).Error
	if err != nil {
		if IsGormNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, NewRepositoryError("GetByTokenHash", err)
	}
	return &t, nil
}

// DeleteByUser removes every refresh token for the given user.
// Used during refresh-rotation and on explicit logout.
func (r *RefreshTokenRepository) DeleteByUser(ctx context.Context, userID string) error {
	if err := r.DB().WithContext(ctx).Where("user_id = ?", userID).Delete(&models.RefreshToken{}).Error; err != nil {
		return NewRepositoryError("DeleteByUser", err)
	}
	return nil
}

// DeleteByHash removes a single token by its hash. Idempotent.
func (r *RefreshTokenRepository) DeleteByHash(ctx context.Context, tokenHash string) error {
	if err := r.DB().WithContext(ctx).Where("token_hash = ?", tokenHash).Delete(&models.RefreshToken{}).Error; err != nil {
		return NewRepositoryError("DeleteByHash", err)
	}
	return nil
}

// PurgeExpired deletes tokens past their expiry. Safe to call periodically.
func (r *RefreshTokenRepository) PurgeExpired(ctx context.Context) (int64, error) {
	res := r.DB().WithContext(ctx).Where("expires_at <= ?", time.Now()).Delete(&models.RefreshToken{})
	if res.Error != nil {
		return 0, NewRepositoryError("PurgeExpired", res.Error)
	}
	return res.RowsAffected, nil
}
