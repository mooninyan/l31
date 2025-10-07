package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/wb-go/wbf/redis"
	"github.com/wb-go/wbf/zlog"
	"notification-service/internal/cfg"
	"notification-service/internal/domain"
	"time"
)

type Storage struct {
	client *redis.Client
}

func NewRedisStorage(cfg *cfg.Config) *Storage {
	rdb := redis.New(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)

	return &Storage{
		client: rdb,
	}
}

func (r *Storage) SaveNotification(ctx context.Context, notification *domain.Notification) error {
	data, err := json.Marshal(notification)
	if err != nil {
		return err
	}

	key := fmt.Sprintf("notification:%s", notification.ID)
	return r.client.Set(ctx, key, data)
}

func (r *Storage) GetNotification(ctx context.Context, id string) (*domain.Notification, error) {
	key := fmt.Sprintf("notification:%s", id)
	data, err := r.client.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	var notification domain.Notification
	err = json.Unmarshal([]byte(data), &notification)
	if err != nil {
		return nil, err
	}

	return &notification, nil
}

func (r *Storage) UpdateNotificationStatus(ctx context.Context, id, status string) error {
	notification, err := r.GetNotification(ctx, id)
	if err != nil {
		return err
	}

	notification.Status = status
	notification.UpdatedAt = time.Now()

	return r.SaveNotification(ctx, notification)
}

func (r *Storage) DeleteNotification(ctx context.Context, id string) error {
	key := fmt.Sprintf("notification:%s", id)
	return r.client.Del(ctx, key).Err()
}

func (r *Storage) Close() {
	err := r.client.Close()
	if err != nil {
		zlog.Logger.Error().Msg(err.Error())
		return
	}
}
