package models

import (
	"time"

	"go.laravel.com/crypt"
)

type WebhookEndpoint struct {
	ID             int64                   `json:"id"`
	PropertyID     int64                   `json:"-"`
	Name           string                  `json:"name"`
	URL            string                  `json:"url"`
	Secret         crypt.Encrypted[string] `json:"-"`
	IsActive       bool                    `json:"is_active"`
	FailingSince   *time.Time              `json:"failing_since"`
	DisabledAt     *time.Time              `json:"disabled_at"`
	DisabledReason *string                 `json:"disabled_reason"`
	CreatedAt      time.Time               `json:"created_at"`
	UpdatedAt      time.Time               `json:"updated_at"`

	Events []WebhookEndpointEvent `json:"events" model:"has_many"`
}
