package models

import (
	"go.laravel.com/numeric"
	"time"
)

type PropertyConciergeSetting struct {
	ID                    int64           `json:"id"`
	PropertyID            int64           `json:"property_id"`
	WelcomeMessage        *string         `json:"welcome_message"`
	ArrivalInstructions   *string         `json:"arrival_instructions"`
	DepartureInstructions *string         `json:"departure_instructions"`
	HouseRules            *string         `json:"house_rules"`
	EmergencyContact      *string         `json:"emergency_contact"`
	WalkInEnabled         bool            `json:"walk_in_enabled"`
	RefundRequestsEnabled bool            `json:"refund_requests_enabled"`
	TestPaymentsEnabled   bool            `json:"test_payments_enabled"`
	SecurityDepositAmount numeric.Decimal `json:"security_deposit_amount"`
	CreatedAt             time.Time       `json:"created_at"`
	UpdatedAt             time.Time       `json:"updated_at"`
}

type PropertyWifiNetwork struct {
	ID                int64     `json:"id"`
	PropertyID        int64     `json:"property_id"`
	SSID              string    `json:"ssid" db:"ssid"`
	PasswordEncrypted *string   `json:"-"`
	Note              *string   `json:"note"`
	IsMain            bool      `json:"is_main"`
	IsActive          bool      `json:"is_active"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
