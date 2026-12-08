package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type PackagePrice struct {
	ID          int64           `json:"id"`
	PropertyID  int64           `json:"-"`
	RatePlanID  int64           `json:"rate_plan_id"`
	UnitTypeID  *int64          `json:"unit_type_id"`
	ArrivalFrom date.Date       `json:"arrival_from"`
	ArrivalTo   date.Date       `json:"arrival_to"`
	MinPax      *int            `json:"min_pax"`
	MaxPax      *int            `json:"max_pax"`
	Amount      numeric.Decimal `json:"amount"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Property     *Property                 `json:"-" model:"belongs_to"`
	RatePlan     *RatePlan                 `json:"-" model:"belongs_to"`
	ChildAmounts []PackagePriceChildAmount `json:"child_amounts,omitzero" model:"has_many"`
}

type PackagePriceChildAmount struct {
	ID             int64           `json:"id"`
	PackagePriceID int64           `json:"package_price_id"`
	AgeGroupID     int64           `json:"age_group_id"`
	Amount         numeric.Decimal `json:"amount"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

type RatePlanArrivalWeekday struct {
	ID         int64     `json:"id"`
	RatePlanID int64     `json:"rate_plan_id"`
	Weekday    Weekday   `json:"weekday"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
