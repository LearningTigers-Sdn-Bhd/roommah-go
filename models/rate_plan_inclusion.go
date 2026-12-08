package models

import (
	"time"

	"go.laravel.com/numeric"
)

type RatePlanInclusion struct {
	ID              int64           `json:"id"`
	PropertyID      int64           `json:"-"`
	RatePlanID      int64           `json:"rate_plan_id"`
	ChargeItemID    int64           `json:"charge_item_id"`
	MealPeriodID    *int64          `json:"meal_period_id"`
	ChargingUnit    ChargingUnit    `json:"charging_unit"`
	Quantity        int             `json:"quantity" db:",default"`
	AllocatedAmount numeric.Decimal `json:"allocated_amount"`
	StartsOn        InclusionStart  `json:"starts_on" db:",default"`
	EndsOn          InclusionEnd    `json:"ends_on" db:",default"`
	Position        int             `json:"position" db:",default"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	Property   *Property   `json:"-" model:"belongs_to"`
	RatePlan   *RatePlan   `json:"-" model:"belongs_to"`
	ChargeItem *ChargeItem `json:"charge_item,omitzero" model:"belongs_to"`
	MealPeriod *MealPeriod `json:"meal_period,omitzero" model:"belongs_to"`
}
