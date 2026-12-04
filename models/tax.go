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
	ID          int64           `json:"id"`
	PropertyID  int64           `json:"property_id"`
	Name        string          `json:"name"`
	Code        string          `json:"code"`
	RateType    TaxRateType     `json:"rate_type"`
	Rate        numeric.Decimal `json:"rate"`
	IsInclusive bool            `json:"is_inclusive" db:",default"`
	Enabled     bool            `json:"enabled" db:",default"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Property *Property `json:"property,omitzero" model:"belongs_to"`
}
