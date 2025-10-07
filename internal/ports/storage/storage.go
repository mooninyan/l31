package storage

import (
	"context"
	"notification-service/internal/domain"
)

type Repository interface {
	SaveNotification(ctx context.Context, notification *domain.Notification) error
	GetNotification(ctx context.Context, id string) (*domain.Notification, error)
	UpdateNotificationStatus(ctx context.Context, id, status string) error
	DeleteNotification(ctx context.Context, id string) error
}
