package listener

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"notification-service/internal/adapters/rabbitmq"
	"notification-service/internal/domain"
	"notification-service/internal/ports/queue"
	"notification-service/internal/usecase/notification"
)

type NotificationListener struct {
	queue queue.PubSub
	serv  *notification.Service
}

func NewNotificationListener(queue *rabbitmq.RabbitMQ, service *notification.Service) *NotificationListener {
	return &NotificationListener{queue, service}
}

func (s *NotificationListener) Listen(ctx context.Context) error {
	msgs, err := s.queue.ConsumeNotifications()
	if err != nil {
		return fmt.Errorf("consume initialisation error: %v", err)
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-msgs:
			if !ok {
				// channel closed
				return nil
			}
			log.Printf("message recieved: %s", string(msg))
			noti := &domain.Notification{}
			err = json.Unmarshal(msg, noti)
			if err != nil {
				return err
			}
			err = s.serv.ProcessNotification(ctx, noti)
			if err != nil {
				return err
			}
		}
	}
}
