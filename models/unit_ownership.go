package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type UnitOwnershipPeriod struct {
	ID                   int64           `json:"id"`
	PropertyID           int64           `json:"property_id"`
	UnitID               int64           `json:"unit_id"`
	StartsOn             date.Date       `json:"starts_on"`
	EndsOn               *date.Date      `json:"ends_on"`
	ManagementFeePercent numeric.Decimal `json:"management_fee_percent" db:",default"`
	CreatedAt            time.Time       `json:"created_at"`
	UpdatedAt            time.Time       `json:"updated_at"`

	Unit   *Unit                `json:"unit,omitzero" model:"belongs_to"`
	Shares []UnitOwnershipShare `json:"shares,omitzero" model:"has_many"`
}

func (p UnitOwnershipPeriod) CoversDate(d date.Date) bool {
	if d.Before(p.StartsOn) {
		return false
	}
	return p.EndsOn == nil || !d.After(*p.EndsOn)
}

func (p UnitOwnershipPeriod) OwnerPayoutRatioPercent() numeric.Decimal {
	return numeric.FromInt(100).Sub(p.ManagementFeePercent).Round(2)
}

type UnitOwnershipShare struct {
	ID           int64           `json:"id"`
	PropertyID   int64           `json:"property_id"`
	PeriodID     int64           `json:"period_id"`
	UnitID       int64           `json:"unit_id"`
	UnitOwnerID  int64           `json:"unit_owner_id"`
	SharePercent numeric.Decimal `json:"share_percent"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	Period    *UnitOwnershipPeriod `json:"period,omitzero" model:"belongs_to"`
	Unit      *Unit                `json:"unit,omitzero" model:"belongs_to"`
	UnitOwner *UnitOwner           `json:"unit_owner,omitzero" model:"belongs_to"`
}
