package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type BookingHoldStatus string

const (
	BookingHeld      BookingHoldStatus = "held"
	BookingExpired   BookingHoldStatus = "expired"
	BookingConfirmed BookingHoldStatus = "confirmed"
)

func (s BookingHoldStatus) Label() string {
	switch s {
	case BookingHeld:
		return "Held"
	case BookingExpired:
		return "Expired"
	case BookingConfirmed:
		return "Confirmed"
	default:
		return string(s)
	}
}

type BookingHold struct {
	CheckoutSecretDigest *string           `json:"-"`
	ConciergePriorHoldID int64             `json:"-"`
	ConciergeQuoteID     *int64            `json:"-"`
	CancellationPolicyID *int64            `json:"-"`
	PrimaryDeposit       *numeric.Decimal  `json:"-"`
	ForeignGuest         bool              `json:"-"`
	AcceptedNights       *string           `json:"-"`
	ID                   int64             `json:"-"`
	PropertyID           int64             `json:"-"`
	UnitID               int64             `json:"-"`
	UnitTypeID           int64             `json:"-"`
	RatePlanID           int64             `json:"-"`
	TokenDigest          string            `json:"-"`
	ClientID             *int64            `json:"-"`
	GuestDetails         *string           `json:"-"`
	GuestIPDigest        *string           `json:"-"`
	Status               BookingHoldStatus `json:"status"`
	ArrivalDate          date.Date         `json:"arrival"`
	DepartureDate        date.Date         `json:"departure"`
	Adults               int               `json:"adults"`
	Children             int               `json:"children"`
	Total                numeric.Decimal   `json:"total"`
	DueNow               numeric.Decimal   `json:"due_now"`
	QuoteVersion         string            `json:"quote_version"`
	CancellationDays     int               `json:"-"`
	CancellationPercent  numeric.Decimal   `json:"-"`
	ExpiresAt            time.Time         `json:"expires_at"`
	StayID               *int64            `json:"-"`
	CreatedAt            time.Time         `json:"-"`
	UpdatedAt            time.Time         `json:"-"`
}

func (h BookingHold) IsOpen(now time.Time) bool {
	return h.Status == BookingHeld && now.Before(h.ExpiresAt)
}
