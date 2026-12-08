package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type TransactionKind string

const (
	TransactionCharge     TransactionKind = "charge"
	TransactionTax        TransactionKind = "tax"
	TransactionPayment    TransactionKind = "payment"
	TransactionAdjustment TransactionKind = "adjustment"
	TransactionRefund     TransactionKind = "refund"
)

type FolioLine struct {
	ID              int64           `json:"id"`
	FolioID         int64           `json:"folio_id"`
	ChargeItemID    *int64          `json:"charge_item_id"`
	TaxID           *int64          `json:"tax_id"`
	Kind            TransactionKind `json:"kind"`
	Description     string          `json:"description"`
	Quantity        int             `json:"quantity" db:",default"`
	UnitAmount      numeric.Decimal `json:"unit_amount"`
	Amount          numeric.Decimal `json:"amount"`
	PostingDate     date.Date       `json:"posting_date"`
	ServiceDate     date.Date       `json:"service_date"`
	SourceType      *string         `json:"source_type"`
	SourceID        *int64          `json:"source_id"`
	ParentLineID    *int64          `json:"parent_line_id"`
	ReversalOfID    *int64          `json:"reversal_of_id"`
	TransferGroupID *string         `json:"transfer_group_id"`
	Migrated        bool            `json:"migrated" db:",default"`
	ManualBatchID   *int64          `json:"manual_batch_id"`
	IdempotencyKey  string          `json:"idempotency_key"`
	UserID          *int64          `json:"user_id"`
	CreatedAt       time.Time       `json:"created_at"`

	Folio *Folio `json:"folio,omitzero" model:"belongs_to"`
}
