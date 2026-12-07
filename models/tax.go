package models

import (
	"time"

	"go.laravel.com/numeric"
)

type TaxRateType string

const (
	TaxRatePercent TaxRateType = "percent"
	TaxRateFlat    TaxRateType = "flat"
)

type Tax struct {
	ID                int64           `json:"id"`
	PropertyID        int64           `json:"property_id"`
	TransactionCodeID *int64          `json:"transaction_code_id"`
	Name              string          `json:"name"`
	Code              string          `json:"code"`
	RateType          TaxRateType     `json:"rate_type"`
	Rate              numeric.Decimal `json:"rate"`
	IsInclusive       bool            `json:"is_inclusive" db:",default"`
	ForeignGuestsOnly bool            `json:"foreign_guests_only" db:",default"`
	CollectAtCheckIn  bool            `json:"collect_at_check_in" db:",default"`
	CanBeWaived       bool            `json:"can_be_waived" db:",default"`
	Enabled           bool            `json:"enabled" db:",default"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`

	Property        *Property        `json:"property,omitzero" model:"belongs_to"`
	TransactionCode *TransactionCode `json:"transaction_code,omitzero" model:"belongs_to"`
}
