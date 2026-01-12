package domain

import (
	"time"
)

type WebhookStatus string

const (
	WebhookStatusPending WebhookStatus = "pending"
	WebhookStatusSent    WebhookStatus = "sent"
	WebhookStatusFailed  WebhookStatus = "failed"
)

type WebhookTask struct {
	ID              int64         `json:"id"`
	LocationCheckID int64         `json:"location_check_id"`
	UserID          string        `json:"user_id"`
	Payload         []byte        `json:"payload"`
	Status          WebhookStatus `json:"status"`
	Attempts        int           `json:"attempts"`
	LastAttemptAt   *time.Time    `json:"last_attempt_at,omitempty"`
	CreatedAt       time.Time     `json:"created_at"`
}

type WebhookPayload struct {
	EventType  string     `json:"event_type"`
	UserID     string     `json:"user_id"`
	Latitude   float64    `json:"latitude"`
	Longitude  float64    `json:"longitude"`
	Incidents  []Incident `json:"incidents"`
	OccurredAt time.Time  `json:"occurred_at"`
}
