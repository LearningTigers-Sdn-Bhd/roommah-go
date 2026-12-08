package models

import (
	"time"

	"go.laravel.com/numeric"
)

type PaymentProof struct {
	ID            int64              `json:"id"`
	PropertyID    int64              `json:"-"`
	StayGroupID   *int64             `json:"-"`
	CompanyID     *int64             `json:"-"`
	ArInvoiceID   *int64             `json:"ar_invoice_id"`
	BankAccountID *int64             `json:"bank_account_id"`
	UploadedBy    int64              `json:"-"`
	Amount        numeric.Decimal    `json:"amount"`
	Reference     *string            `json:"reference"`
	FilePath      string             `json:"-"`
	FileName      string             `json:"file_name"`
	FileMime      string             `json:"-"`
	FileSize      int64              `json:"-"`
	StatusLabel   string             `json:"status_label" db:"-"`
	Status        PaymentProofStatus `json:"status" db:",default"`
	RejectReason  *string            `json:"reject_reason"`
	ReviewedBy    *int64             `json:"-"`
	ReviewedAt    *time.Time         `json:"reviewed_at"`
	PaymentID     *int64             `json:"payment_id"`
	ArPaymentID   *int64             `json:"ar_payment_id"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"-"`
}
