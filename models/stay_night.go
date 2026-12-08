package models

import (
	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type StayNight struct {
	ID               int64            `json:"id"`
	StayID           int64            `json:"stay_id"`
	Date             date.Date        `json:"date"`
	UnitID           *int64           `json:"unit_id"`
	BedID            *int64           `json:"bed_id"`
	RatePlanID       int64            `json:"rate_plan_id"`
	BaseAmount       numeric.Decimal  `json:"base_amount"`
	ExtraAmount      numeric.Decimal  `json:"extra_amount" db:",default"`
	SupplementAmount numeric.Decimal  `json:"supplement_amount" db:",default"`
	DiscountAmount   numeric.Decimal  `json:"discount_amount" db:",default"`
	OverrideAmount   *numeric.Decimal `json:"override_amount"`
	OverrideReason   *string          `json:"override_reason"`
	Amount           numeric.Decimal  `json:"amount"`

	Stay     *Stay     `json:"stay,omitzero" model:"belongs_to"`
	Unit     *Unit     `json:"unit,omitzero" model:"belongs_to"`
	Bed      *Bed      `json:"bed,omitzero" model:"belongs_to"`
	RatePlan *RatePlan `json:"rate_plan,omitzero" model:"belongs_to"`
}
