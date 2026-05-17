package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
	"promptory-backend/internal/models"
)

// NotificationRepository stores in-app notifications.
// Real-time delivery happens via Redis pub/sub + WebSocket; the row in this
// table is the durable record that survives reconnect.
type NotificationRepository struct {
	*BaseRepository
}

func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	return &NotificationRepository{NewBaseRepository(db)}
}

func (r *NotificationRepository) Create(ctx context.Context, n *models.Notification) error {
	if err := r.DB().WithContext(ctx).Create(n).Error; err != nil {
		return NewRepositoryError("Create", err)
	}
	return nil
}

func (r *NotificationRepository) GetUnreadByUser(ctx context.Context, userID string) ([]models.Notification, error) {
	var out []models.Notification
	err := r.DB().WithContext(ctx).
		Where("user_id = ? AND is_read = ?", userID, false).
		Order("sent_at DESC").
		Limit(100).
		Find(&out).Error
	if err != nil {
		return nil, NewRepositoryError("GetUnreadByUser", err)
	}
	return out, nil
}

func (r *NotificationRepository) MarkAsRead(ctx context.Context, notificationID string) error {
	now := time.Now()
	res := r.DB().WithContext(ctx).Model(&models.Notification{}).
		Where("id = ?", notificationID).
		Updates(map[string]any{"is_read": true, "read_at": now})
	if res.Error != nil {
		return NewRepositoryError("MarkAsRead", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *NotificationRepository) MarkAllAsReadForUser(ctx context.Context, userID string) error {
	now := time.Now()
	res := r.DB().WithContext(ctx).Model(&models.Notification{}).
		Where("user_id = ? AND is_read = ?", userID, false).
		Updates(map[string]any{"is_read": true, "read_at": now})
	if res.Error != nil {
		return NewRepositoryError("MarkAllAsReadForUser", res.Error)
	}
	return nil
}

func (r *NotificationRepository) ListByUser(ctx context.Context, userID string, p Pagination) ([]models.Notification, int64, error) {
	db := r.DB().WithContext(ctx).Model(&models.Notification{}).Where("user_id = ?", userID)
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, NewRepositoryError("ListByUser.Count", err)
	}
	page, size := p.Normalize()
	var out []models.Notification
	if err := db.Order("sent_at DESC").Offset((page - 1) * size).Limit(size).Find(&out).Error; err != nil {
		return nil, 0, NewRepositoryError("ListByUser", err)
	}
	return out, total, nil
}

func (r *NotificationRepository) UnreadCount(ctx context.Context, userID string) (int64, error) {
	var n int64
	err := r.DB().WithContext(ctx).Model(&models.Notification{}).
		Where("user_id = ? AND is_read = ?", userID, false).
		Count(&n).Error
	return n, err
}
