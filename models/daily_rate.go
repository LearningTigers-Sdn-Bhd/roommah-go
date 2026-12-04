package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type DailyRate struct {
	ID                int64            `json:"id"`
	PropertyID        int64            `json:"property_id"`
	UnitTypeID        int64            `json:"unit_type_id"`
	RatePlanID        int64            `json:"rate_plan_id"`
	Date              date.Date        `json:"date"`
	Amount            *numeric.Decimal `json:"amount"`
	MinStay           *int             `json:"min_stay"`
	MaxStay           *int             `json:"max_stay"`
	ClosedToArrival   bool             `json:"closed_to_arrival" db:",default"`
	ClosedToDeparture bool             `json:"closed_to_departure" db:",default"`
	StopSell          bool             `json:"stop_sell" db:",default"`
	CreatedAt         time.Time        `json:"created_at"`
	UpdatedAt         time.Time        `json:"updated_at"`
}

type RateOccupancyPrice struct {
	ID          int64           `json:"id"`
	DailyRateID int64           `json:"daily_rate_id"`
	Adults      int             `json:"adults"`
	Amount      numeric.Decimal `json:"amount"`
}
