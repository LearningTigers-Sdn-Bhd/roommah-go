package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type ConciergeQuote struct {
	ID            int64           `json:"-"`
	PropertyID    int64           `json:"-"`
	Token         string          `json:"-"`
	AIThreadID    string          `json:"-" db:"ai_thread_id"`
	AITurnID      *int64          `json:"-" db:"ai_turn_id"`
	BookingHoldID *int64          `json:"-"`
	UnitTypeID    int64           `json:"unit_type_id"`
	RatePlanID    int64           `json:"rate_plan_id"`
	ArrivalDate   date.Date       `json:"arrival"`
	DepartureDate date.Date       `json:"departure"`
	Adults        int             `json:"adults"`
	QuotedTotal   numeric.Decimal `json:"quoted_total"`
	ExpiresAt     time.Time       `json:"expires_at"`
}

func (ConciergeQuote) TableName() string {
	return "concierge_quotes"
}
