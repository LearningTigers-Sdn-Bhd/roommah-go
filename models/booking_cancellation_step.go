package models

import "go.laravel.com/numeric"

type BookingCancellationStep struct {
	ID         int64           `json:"-"`
	PolicyID   int64           `json:"-"`
	DaysBefore int             `json:"days_before"`
	Value      numeric.Decimal `json:"value"`
}
