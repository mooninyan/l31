package smtp

import (
	"encoding/json"
	"fmt"
	"net/smtp"
)

// Client is a client for work with e-mail
type Client struct {
	APIUrl string
}

// NewClient produce new Client for sending to URL API Mail
func NewClient(apiUrl string) *Client {
	return &Client{
		APIUrl: apiUrl,
	}
}

// Message is a struct for e-mail message
type Message struct {
	To   []string `json:"To"`
	Body string   `json:"Body"`
}

// SendMessage sends a message by address
func (c *Client) SendMessage(msg Message) error {
	jsonData, err := json.Marshal(msg.Body)
	if err != nil {
		return fmt.Errorf("see error: %v", err)
	}

	err = smtp.SendMail(c.APIUrl, nil, "notification@l31.com", msg.To, jsonData)
	if err != nil {
		return fmt.Errorf("sending error: %v", err)
	}

	return nil
}
