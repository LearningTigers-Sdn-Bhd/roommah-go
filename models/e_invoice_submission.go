package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type EInvoiceKind string

const (
	EInvoiceInvoice EInvoiceKind = "invoice"
	EInvoiceCredit  EInvoiceKind = "credit_note"
	EInvoiceRefund  EInvoiceKind = "refund_note"
	EInvoiceMonthly EInvoiceKind = "monthly"
)

func (k EInvoiceKind) Code() string {
	switch k {
	case EInvoiceCredit:
		return "02"
	case EInvoiceRefund:
		return "04"
	default:
		return "01"
	}
}

type EInvoiceStatus string

const (
	EInvoicePreparing EInvoiceStatus = "preparing"
	EInvoiceSubmitted EInvoiceStatus = "submitted"
	EInvoiceValid     EInvoiceStatus = "valid"
	EInvoiceRejected  EInvoiceStatus = "rejected"
	EInvoiceCancelled EInvoiceStatus = "cancelled"
)

type EInvoiceSubmission struct {
	RequestedByGuest  bool            `json:"requested_by_guest"`
	ID                int64           `json:"id"`
	PropertyID        int64           `json:"-"`
	FolioID           *int64          `json:"folio_id"`
	OriginalID        *int64          `json:"original_id"`
	Month             *date.Date      `json:"month"`
	Number            string          `json:"number"`
	Kind              EInvoiceKind    `json:"kind"`
	Status            EInvoiceStatus  `json:"status"`
	Total             numeric.Decimal `json:"total"`
	Sandbox           bool            `json:"sandbox"`
	BuyerName         string          `json:"buyer_name"`
	SnapshotEncrypted string          `json:"-"`
	IdempotencyKey    string          `json:"-"`
	SubmissionUID     *string         `json:"-"`
	UUID              *string         `json:"uuid"`
	LongID            *string         `json:"-"`
	SentAt            *time.Time      `json:"sent_at"`
	ValidatedAt       *time.Time      `json:"validated_at"`
	CancelledAt       *time.Time      `json:"cancelled_at"`
	CancelKey         *string         `json:"-"`
	CancelReason      *string         `json:"-"`
	CancelActorID     *int64          `json:"-"`
	CancelFailed      bool            `json:"cancel_failed"`
	StatusMessage     *string         `json:"status_message"`
	CreatedBy         *int64          `json:"-"`
	CreatedAt         time.Time       `json:"created_at"`
}

func (EInvoiceSubmission) TableName() string { return "e_invoice_submissions" }
