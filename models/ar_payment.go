package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type ArPayment struct {
	ID              int64           `json:"id"`
	PropertyID      int64           `json:"property_id"`
	CompanyID       int64           `json:"company_id"`
	PaymentMethodID int64           `json:"payment_method_id"`
	Amount          numeric.Decimal `json:"amount"`
	ReceivedOn      date.Date       `json:"received_on"`
	Reference       *string         `json:"reference"`
	Notes           *string         `json:"notes"`
	ReceiptNumber   *string         `json:"receipt_number"`
	IdempotencyKey  string          `json:"-"`
	ReceivedBy      int64           `json:"received_by"`
	VoidedAt        *time.Time      `json:"voided_at"`
	VoidedBy        *int64          `json:"voided_by"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

func (p ArPayment) DisplayNumber() string {
	if p.ReceiptNumber != nil {
		return *p.ReceiptNumber
	}
	if p.Reference != nil {
		return "Old system · " + *p.Reference
	}
	return "Old system"
}
