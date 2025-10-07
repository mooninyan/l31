package domain

import (
	"time"
)

type Notification struct {
	ID         string    `json:"id"`
	Message    string    `json:"message"`
	SendTime   time.Time `json:"send_time"`
	Channel    string    `json:"channel"` // mail
	Recipient  string    `json:"recipient"`
	Status     string    `json:"status"` // pending, sent, failed, cancelled
	RetryCount int       `json:"retry_count"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
