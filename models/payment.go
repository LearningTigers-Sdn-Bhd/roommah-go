package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type PaymentMethod string

const (
	PaymentCash PaymentMethod = "cash"
)

func (m PaymentMethod) Label() string {
	switch m {
	case PaymentCash:
		return "Cash"
	default:
		return string(m)
	}
}

type PaymentPurpose string

const (
	PurposeAdvance         PaymentPurpose = "advance"
	PurposeSettlement      PaymentPurpose = "settlement"
	PurposeSecurityDeposit PaymentPurpose = "security_deposit"
)

func (p PaymentPurpose) Label() string {
	switch p {
	case PurposeAdvance:
		return "Advance"
	case PurposeSettlement:
		return "Settlement"
	case PurposeSecurityDeposit:
		return "Security deposit"
	default:
		return string(p)
	}
}

func (p PaymentPurpose) FolioRowLabel() string {
	switch p {
	case PurposeAdvance, PurposeSecurityDeposit:
		return p.Label()
	default:
		return ""
	}
}

func PaymentPurposeOptions() []EnumOption {
	return []EnumOption{
		{Value: string(PurposeSettlement), Label: PurposeSettlement.Label()},
		{Value: string(PurposeAdvance), Label: PurposeAdvance.Label()},
		{Value: string(PurposeSecurityDeposit), Label: PurposeSecurityDeposit.Label()},
	}
}

type PaymentStatus string

const (
	PaymentCompleted PaymentStatus = "completed"
)

type Payment struct {
	ID            int64           `json:"id"`
	PropertyID    int64           `json:"property_id"`
	FolioID       int64           `json:"folio_id"`
	Method        PaymentMethod   `json:"method" db:",default"`
	Purpose       PaymentPurpose  `json:"purpose"`
	Status        PaymentStatus   `json:"status" db:",default"`
	Amount        numeric.Decimal `json:"amount"`
	Reference     *string         `json:"reference"`
	Notes         *string         `json:"notes"`
	ReceivedOn    date.Date       `json:"received_on"`
	ReceiptNumber string          `json:"receipt_number"`
	FolioLineID   int64           `json:"folio_line_id"`
	ReceivedBy    *int64          `json:"received_by"`
	ReceivedAt    time.Time       `json:"received_at"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`

	Folio     *Folio     `json:"folio,omitzero" model:"belongs_to"`
	FolioLine *FolioLine `json:"folio_line,omitzero" model:"belongs_to"`
}
