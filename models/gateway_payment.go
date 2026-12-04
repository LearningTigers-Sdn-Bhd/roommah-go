package models

import (
	"time"

	"go.laravel.com/numeric"
)

type GatewayPaymentStatus string

const (
	GatewayPaymentCreated GatewayPaymentStatus = "created"
	GatewayPaymentPaid    GatewayPaymentStatus = "paid"
	GatewayPaymentFailed  GatewayPaymentStatus = "failed"
)

type GatewayPayment struct {
	ID               int64                `json:"id"`
	PropertyID       int64                `json:"property_id"`
	StayID           int64                `json:"stay_id"`
	FolioID          *int64               `json:"folio_id"`
	GatewayAccount   string               `json:"gateway_account"`
	Mode             string               `json:"mode"`
	OrderID          string               `json:"order_id"`
	GatewayPaymentID *string              `json:"gateway_payment_id"`
	Amount           numeric.Decimal      `json:"amount"`
	Status           GatewayPaymentStatus `json:"status"`
	GatewayPayload   *string              `json:"gateway_payload"`
	CreatedBy        *int64               `json:"created_by"`
	CreatedAt        time.Time            `json:"created_at"`
	UpdatedAt        time.Time            `json:"updated_at"`
}

type GatewayEvent struct {
	ID             int64      `json:"id"`
	GatewayAccount string     `json:"gateway_account"`
	Mode           string     `json:"mode"`
	EventID        string     `json:"event_id"`
	EventType      string     `json:"event_type"`
	Payload        string     `json:"payload"`
	ProcessedAt    *time.Time `json:"processed_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
