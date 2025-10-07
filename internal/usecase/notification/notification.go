package notification

import (
	"context"
	"fmt"
	"github.com/wb-go/wbf/zlog"
	"log"
	"notification-service/internal/domain"
	"notification-service/internal/ports/queue"
	"notification-service/internal/ports/storage"
	"notification-service/internal/transport/smtp"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	RabbitMQ     queue.PubSub
	redisStorage storage.Repository
	mailClient   *smtp.Client
}

func NewNotificationService(redisStorage storage.Repository, rabbitMQ queue.PubSub, client *smtp.Client) *Service {
	return &Service{
		redisStorage: redisStorage,
		RabbitMQ:     rabbitMQ,
		mailClient:   client,
	}
}

func (s *Service) CreateNotification(ctx context.Context, req *Request) (*domain.Notification, error) {
	// Create notification object
	noti := &domain.Notification{
		ID:         uuid.New().String(),
		Message:    req.Message,
		SendTime:   req.SendTime,
		Channel:    req.Channel,
		Recipient:  req.Recipient,
		Status:     "pending",
		RetryCount: 0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	// Save to Redis
	if err := s.redisStorage.SaveNotification(ctx, noti); err != nil {
		return nil, err
	}

	// Publish to RabbitMQ
	if err := s.RabbitMQ.PublishNotification(noti); err != nil {
		return nil, err
	}

	return noti, nil
}

func (s *Service) GetNotification(ctx context.Context, id string) (*domain.Notification, error) {
	return s.redisStorage.GetNotification(ctx, id)
}

func (s *Service) DeleteNotification(ctx context.Context, id string) error {
	// Update status to cancelled
	if err := s.redisStorage.UpdateNotificationStatus(ctx, id, "cancelled"); err != nil {
		return err
	}

	return nil
}

func (s *Service) ProcessNotification(ctx context.Context, notification *domain.Notification) error {
	// Check if notification is cancelled
	if notification.Status == "cancelled" {
		log.Printf("Notification %s is cancelled, skipping", notification.ID)
		return nil
	}

	// Check if notification should be sent now
	if time.Now().Before(notification.SendTime) {
		// Not time to send yet, requeue with delay
		log.Printf("Notification %s is not due yet, requeuing", notification.ID)
		return s.RabbitMQ.PublishNotification(notification)
	}

	// Send notification
	if err := s.sendNotification(notification); err != nil {
		// Handle failure with retry logic
		return s.handleFailure(ctx, notification, err)
	}

	// Update status to sent
	log.Printf("Notification %s sent successfully", notification.ID)
	return s.redisStorage.UpdateNotificationStatus(ctx, notification.ID, "sent")
}

func (s *Service) sendNotification(notification *domain.Notification) error {
	// This is where we would implement actual notification sending logic
	// For now, we'll just log the notification
	log.Printf("Sending notification %s via %s to %s: %s",
		notification.ID, notification.Channel, notification.Recipient, notification.Message)

	if notification.Channel == "mail" {
		return s.mailClient.SendMessage(smtp.Message{
			To:   []string{notification.Recipient},
			Body: notification.Message,
		})
	} else {
		zlog.Logger.Info().Msg(fmt.Sprintf("channel=%s not implement", notification.Channel))
	}
	return nil
}

func (s *Service) handleFailure(ctx context.Context, notification *domain.Notification, err error) error {
	log.Printf("Failed to send notification %s: %v", notification.ID, err)

	// Increment retry count
	notification.RetryCount++
	notification.UpdatedAt = time.Now()

	// Check if we've exceeded max retries (let's say 5)
	if notification.RetryCount > 5 {
		log.Printf("Notification %s exceeded max retries, marking as failed", notification.ID)
		notification.Status = "failed"
		return s.redisStorage.SaveNotification(ctx, notification)
	}

	// Update status to failed (temporary)
	notification.Status = "failed_temp"

	// Save updated notification
	if err := s.redisStorage.SaveNotification(ctx, notification); err != nil {
		return err
	}

	// Calculate delay with exponential backoff (min 1 minute, max 24 hours)
	delay := time.Duration(1<<uint(notification.RetryCount)) * time.Minute
	if delay > 24*time.Hour {
		delay = 24 * time.Hour
	}

	// Set new send time
	notification.SendTime = time.Now().Add(delay)
	notification.Status = "pending"

	// Requeue with delay
	log.Printf("Requeuing notification %s with delay of %v", notification.ID, delay)
	return s.RabbitMQ.PublishNotification(notification)
}
