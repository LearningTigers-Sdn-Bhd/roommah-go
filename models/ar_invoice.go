package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type ArInvoice struct {
	ID                 int64           `json:"id"`
	PropertyID         int64           `json:"property_id"`
	CompanyID          int64           `json:"company_id"`
	FolioID            *int64          `json:"folio_id"`
	CreditForInvoiceID *int64          `json:"credit_for_invoice_id"`
	Type               ArInvoiceType   `json:"type"`
	Number             string          `json:"number"`
	IssuedOn           date.Date       `json:"issued_on"`
	DueOn              *date.Date      `json:"due_on"`
	Amount             numeric.Decimal `json:"amount"`
	Reason             *string         `json:"reason"`
	Status             ArInvoiceStatus `json:"status"`
	Migrated           bool            `json:"migrated" db:",default"`
	CreatedBy          int64           `json:"created_by"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}
