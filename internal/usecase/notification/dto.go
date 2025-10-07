package notification

import "time"

type Request struct {
	Message   string    `json:"message" binding:"required"`
	SendTime  time.Time `json:"send_time" binding:"required"`
	Channel   string    `json:"channel" binding:"required"`
	Recipient string    `json:"recipient" binding:"required"`
}
