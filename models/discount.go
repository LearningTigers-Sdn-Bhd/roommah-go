package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Discount struct {
	ID                int64            `json:"id"`
	PropertyID        int64            `json:"property_id"`
	TransactionCodeID int64            `json:"transaction_code_id"`
	Type              DiscountType     `json:"type"`
	Value             *numeric.Decimal `json:"value"`
	AllowOverride     bool             `json:"allow_override"`
	Scope             DiscountScope    `json:"scope"`
	Position          int              `json:"position"`
	Active            bool             `json:"active"`
	CreatedAt         time.Time        `json:"created_at"`
	UpdatedAt         time.Time        `json:"updated_at"`
}
