package models

import "time"

type WebhookDeliveryAttempt struct {
	ID                int64     `json:"id"`
	WebhookDeliveryID int64     `json:"-"`
	Attempt           int       `json:"attempt"`
	ResponseStatus    *int      `json:"response_status"`
	Error             *string   `json:"error"`
	DurationMS        int64     `json:"duration_ms"`
	AttemptedAt       time.Time `json:"attempted_at"`
}
