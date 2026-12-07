package models

import "time"

type TaxWaiverReason string

const (
	TaxPaidElsewhere TaxWaiverReason = "paid_elsewhere"
	TaxGuestReceipt  TaxWaiverReason = "guest_receipt"
)

func (r TaxWaiverReason) Valid() bool { return r == TaxPaidElsewhere || r == TaxGuestReceipt }

func (r TaxWaiverReason) Label() string {
	if r == TaxGuestReceipt {
		return "Guest has a receipt"
	}
	return "Paid to someone else"
}

// StayTaxWaiver stops a tax being charged on one stay's nights because it was paid elsewhere.
type StayTaxWaiver struct {
	ID         int64           `json:"id"`
	PropertyID int64           `json:"property_id"`
	StayID     int64           `json:"stay_id"`
	TaxID      int64           `json:"tax_id"`
	Reason     TaxWaiverReason `json:"reason"`
	PaidTo     *string         `json:"paid_to"`
	Reference  string          `json:"reference"`
	UserID     *int64          `json:"user_id"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}
