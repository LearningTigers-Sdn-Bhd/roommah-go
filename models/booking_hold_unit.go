package models

import (
	"time"

	"go.laravel.com/numeric"
)

type BookingHoldUnit struct {
	ID             int64           `json:"-"`
	BookingHoldID  int64           `json:"-"`
	PropertyID     int64           `json:"-"`
	UnitID         int64           `json:"-"`
	UnitTypeID     int64           `json:"-"`
	RatePlanID     int64           `json:"-"`
	Position       int             `json:"-"`
	Adults         int             `json:"-"`
	Children       int             `json:"-"`
	Deposit        numeric.Decimal `json:"-"`
	AcceptedNights *string         `json:"-"`
	StayID         *int64          `json:"-"`
	CreatedAt      time.Time       `json:"-"`
	UpdatedAt      time.Time       `json:"-"`
}
