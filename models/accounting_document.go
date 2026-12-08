package models

import "time"

type AccountingDocument struct {
	ID              int64                    `json:"id"`
	PropertyID      int64                    `json:"-"`
	ArInvoiceID     *int64                   `json:"-"`
	ArPaymentID     *int64                   `json:"-"`
	Provider        string                   `json:"-" db:",default"`
	Kind            AccountingDocumentKind   `json:"kind"`
	Status          AccountingDocumentStatus `json:"status"`
	IdempotencyKey  string                   `json:"-"`
	CompanyDigest   *string                  `json:"-"`
	ExternalID      *string                  `json:"external_id"`
	ExternalType    *string                  `json:"-"`
	PayloadHash     *string                  `json:"-"`
	Error           *string                  `json:"error"`
	Attempts        int                      `json:"attempts"`
	SentAt          *time.Time               `json:"-"`
	PushedAt        *time.Time               `json:"pushed_at"`
	VoidRequestedAt *time.Time               `json:"-"`
	VoidedAt        *time.Time               `json:"voided_at"`
	CreatedAt       time.Time                `json:"-"`
	UpdatedAt       time.Time                `json:"-"`
}
