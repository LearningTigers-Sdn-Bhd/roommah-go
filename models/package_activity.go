package models

import (
	"time"

	"go.laravel.com/date"
)

type RatePlanActivity struct {
	ID                int64     `json:"id"`
	PropertyID        int64     `json:"-"`
	RatePlanID        int64     `json:"rate_plan_id"`
	ChargeItemID      int64     `json:"charge_item_id"`
	Name              string    `json:"name"`
	StartsAt          *string   `json:"starts_at"`
	EndsAt            *string   `json:"ends_at"`
	DayOffset         int       `json:"day_offset"`
	Active            bool      `json:"active" db:",default"`
	IsDefaultSelected bool      `json:"is_default_selected"`
	Position          int       `json:"position"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`

	ChargeItem *ChargeItem `json:"charge_item,omitzero" model:"belongs_to"`
}

type StayPackageActivity struct {
	ID                 int64     `json:"id"`
	PropertyID         int64     `json:"-"`
	StayID             int64     `json:"stay_id"`
	RatePlanActivityID *int64    `json:"rate_plan_activity_id"`
	ChargeItemID       int64     `json:"charge_item_id"`
	Name               string    `json:"name"`
	ActivityDate       date.Date `json:"activity_date"`
	StartsAt           *string   `json:"starts_at"`
	EndsAt             *string   `json:"ends_at"`
	Quantity           int       `json:"quantity" db:",default"`
	IncludedInPackage  bool      `json:"included_in_package" db:",default"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}
