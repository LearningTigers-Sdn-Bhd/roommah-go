package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type CommissionEntryKind string

const (
	EntryCommission     CommissionEntryKind = "commission"
	EntryCollected      CommissionEntryKind = "collected"
	EntryRefunded       CommissionEntryKind = "refunded"
	EntryRefundFee      CommissionEntryKind = "refund_fee"
	EntryCarriedForward CommissionEntryKind = "carried_forward"
	EntryAdjustment     CommissionEntryKind = "adjustment"
)

type CommissionEntry struct {
	ID               int64               `json:"id"`
	PropertyID       int64               `json:"property_id"`
	BookingHoldID    *int64              `json:"booking_hold_id"`
	StayID           *int64              `json:"stay_id"`
	GatewayPaymentID *int64              `json:"-"`
	GatewayRefundID  *int64              `json:"-"`
	Service          *CommissionService  `json:"service"`
	Kind             CommissionEntryKind `json:"kind"`
	Amount           numeric.Decimal     `json:"amount"`
	Basis            *numeric.Decimal    `json:"basis"`
	Rate             *numeric.Decimal    `json:"rate"`
	DueDate          date.Date           `json:"due_date"`
	Reason           *string             `json:"reason"`
	IdempotencyKey   string              `json:"-"`
	ReversesEntryID  *int64              `json:"reverses_entry_id"`
	PayoutVoucherID  *int64              `json:"payout_voucher_id"`
	CreatedAt        time.Time           `json:"-"`
}
