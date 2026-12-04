package models

import (
	"time"

	"go.laravel.com/numeric"
)

type RatePlan struct {
	ID          int64           `json:"id"`
	PropertyID  int64           `json:"property_id"`
	UnitTypeID  int64           `json:"unit_type_id"`
	Name        string          `json:"name"`
	NightlyRate numeric.Decimal `json:"nightly_rate"`
	Active      bool            `json:"active" db:",default"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Property *Property `json:"property,omitzero" model:"belongs_to"`
	UnitType *UnitType `json:"unit_type,omitzero" model:"belongs_to"`
}
