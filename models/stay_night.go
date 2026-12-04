package models

import (
	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type StayNight struct {
	ID         int64           `json:"id"`
	StayID     int64           `json:"stay_id"`
	Date       date.Date       `json:"date"`
	UnitID     int64           `json:"unit_id"`
	RatePlanID int64           `json:"rate_plan_id"`
	BaseAmount numeric.Decimal `json:"base_amount"`
	Amount     numeric.Decimal `json:"amount"`

	Stay     *Stay     `json:"stay,omitzero" model:"belongs_to"`
	Unit     *Unit     `json:"unit,omitzero" model:"belongs_to"`
	RatePlan *RatePlan `json:"rate_plan,omitzero" model:"belongs_to"`
}
