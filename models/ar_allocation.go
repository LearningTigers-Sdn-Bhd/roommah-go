package models

import (
	"time"

	"go.laravel.com/numeric"
)

type ArAllocation struct {
	ID             int64           `json:"id"`
	PropertyID     int64           `json:"property_id"`
	ArPaymentID    int64           `json:"ar_payment_id"`
	ArInvoiceID    int64           `json:"ar_invoice_id"`
	Amount         numeric.Decimal `json:"amount"`
	CreatedBy      int64           `json:"created_by"`
	ReversedAt     *time.Time      `json:"reversed_at"`
	ReversedBy     *int64          `json:"reversed_by"`
	ReversalReason *string         `json:"reversal_reason"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}
