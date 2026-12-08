package models

import "time"

type CollectedTaxesPayer string

const (
	CollectedTaxGuest   CollectedTaxesPayer = "guest"
	CollectedTaxCompany CollectedTaxesPayer = "company"
)

func (p CollectedTaxesPayer) Valid() bool {
	return p == CollectedTaxGuest || p == CollectedTaxCompany
}

type StayGroup struct {
	ID                      int64                `json:"id"`
	PropertyID              int64                `json:"property_id"`
	BookerID                int64                `json:"booker_id"`
	Reference               string               `json:"reference"`
	Name                    *string              `json:"name"`
	BillingMode             BillingMode          `json:"billing_mode"`
	BookingSourceID         *int64               `json:"booking_source_id"`
	ExternalReference       *string              `json:"external_reference"`
	CompanyID               *int64               `json:"company_id"`
	CollectedTaxesPayer     *CollectedTaxesPayer `json:"collected_taxes_payer"`
	DepositPercent          *int                 `json:"deposit_percent"`
	DepositDueAt            *time.Time           `json:"deposit_due_at"`
	FullPaymentDueAt        *time.Time           `json:"full_payment_due_at"`
	CancellationRequestedAt *time.Time           `json:"cancellation_requested_at"`
	CancellationRequestedBy *int64               `json:"cancellation_requested_by"`
	CreatedAt               time.Time            `json:"created_at"`
	UpdatedAt               time.Time            `json:"updated_at"`
}
