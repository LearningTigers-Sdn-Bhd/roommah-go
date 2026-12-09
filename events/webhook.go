package events

import "time"

type WebhookDeliveryReady struct {
	PropertyID int64
	DeliveryID int64
}

type StayWebhookWelcomeNeeded struct {
	PropertyID int64
	StayID     int64
}

type AIEscalated struct {
	PropertyID    int64
	ThreadID      string
	Place         string
	ReservationID *int64
	EscalatedAt   time.Time
	Summary       string
}
