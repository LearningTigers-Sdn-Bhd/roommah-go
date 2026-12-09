package models

type WebhookEndpointEvent struct {
	ID                int64        `json:"-"`
	WebhookEndpointID int64        `json:"-"`
	Event             WebhookEvent `json:"event"`
}
