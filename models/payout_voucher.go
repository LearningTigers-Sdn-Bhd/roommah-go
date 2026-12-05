package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type PayoutVoucherStatus string

const (
	VoucherDraft          PayoutVoucherStatus = "draft"
	VoucherApproved       PayoutVoucherStatus = "approved"
	VoucherPaid           PayoutVoucherStatus = "paid"
	VoucherCarriedForward PayoutVoucherStatus = "carried_forward"
)

type PayoutVoucher struct {
	ID            int64               `json:"id"`
	PropertyID    int64               `json:"property_id"`
	Number        string              `json:"number"`
	PeriodStart   date.Date           `json:"period_start"`
	PeriodEnd     date.Date           `json:"period_end"`
	DueOn         date.Date           `json:"due_on"`
	Amount        numeric.Decimal     `json:"amount"`
	Status        PayoutVoucherStatus `json:"status"`
	Snapshot      *string             `json:"-"`
	ApprovedBy    *int64              `json:"-"`
	ApprovedAt    *time.Time          `json:"approved_at"`
	PaidBy        *int64              `json:"-"`
	PaidOn        *date.Date          `json:"paid_on"`
	PaidReference *string             `json:"paid_reference"`
}
