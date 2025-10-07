package queue

import "notification-service/internal/domain"

type PubSub interface {
	PublishNotification(notification *domain.Notification) error
	ConsumeNotifications() (<-chan []byte, error)
}
