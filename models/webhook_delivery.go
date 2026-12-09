package models

import (
	"time"

	"go.laravel.com/crypt"
)

type WebhookDeliveryStatus string

const (
	WebhookPending   WebhookDeliveryStatus = "pending"
	WebhookRetrying  WebhookDeliveryStatus = "retrying"
	WebhookDelivered WebhookDeliveryStatus = "delivered"
	WebhookRefused   WebhookDeliveryStatus = "refused"
	WebhookFailed    WebhookDeliveryStatus = "failed"
)

func (s WebhookDeliveryStatus) CanRetry() bool { return s == WebhookRefused || s == WebhookFailed }

func (s WebhookDeliveryStatus) Badge() Badge {
	switch s {
	case WebhookDelivered:
		return Badge{Value: string(s), Label: "Delivered", Tone: ToneSuccess}
	case WebhookRetrying:
		return Badge{Value: string(s), Label: "Retrying", Tone: ToneWarning}
	case WebhookRefused:
		return Badge{Value: string(s), Label: "Refused", Tone: ToneDanger}
	case WebhookFailed:
		return Badge{Value: string(s), Label: "Failed", Tone: ToneDanger}
	default:
		return Badge{Value: string(s), Label: "Pending", Tone: ToneNeutral}
	}
}

type WebhookDelivery struct {
	ID                int64                   `json:"id"`
	PropertyID        int64                   `json:"-"`
	WebhookEndpointID int64                   `json:"webhook_endpoint_id"`
	Event             WebhookEvent            `json:"event"`
	SourceKey         *string                 `json:"-"`
	EventID           string                  `json:"event_id"`
	Body              crypt.Encrypted[string] `json:"-"`
	Destination       string                  `json:"-"`
	IsTest            bool                    `json:"is_test"`
	Status            WebhookDeliveryStatus   `json:"status"`
	Attempts          int                     `json:"attempts"`
	SeriesAttempts    int                     `json:"-"`
	ResponseStatus    *int                    `json:"response_status"`
	Error             *string                 `json:"error"`
	NextAttemptAt     *time.Time              `json:"next_attempt_at"`
	DeliveredAt       *time.Time              `json:"delivered_at"`
	CreatedAt         time.Time               `json:"created_at"`
	UpdatedAt         time.Time               `json:"updated_at"`
}
