package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type PaymentMethod string

const (
	PaymentCash         PaymentMethod = "cash"
	PaymentCard         PaymentMethod = "card"
	PaymentBankTransfer PaymentMethod = "bank_transfer"
	PaymentEWallet      PaymentMethod = "e_wallet"
	PaymentOnline       PaymentMethod = "online"
	PaymentOtaCollected PaymentMethod = "ota_collected"
	PaymentOldSystem    PaymentMethod = "old_system"
)

func (m PaymentMethod) Label() string {
	switch m {
	case PaymentCash:
		return "Cash"
	case PaymentCard:
		return "Card"
	case PaymentBankTransfer:
		return "Bank transfer"
	case PaymentEWallet:
		return "E-wallet"
	case PaymentOnline:
		return "Online"
	case PaymentOtaCollected:
		return "OTA collected"
	case PaymentOldSystem:
		return "Old system"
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
	ID              int64           `json:"id"`
	PropertyID      int64           `json:"property_id"`
	FolioID         int64           `json:"folio_id"`
	PaymentMethodID *int64          `json:"payment_method_id"`
	Method          PaymentMethod   `json:"method" db:",default"`
	Purpose         PaymentPurpose  `json:"purpose"`
	Status          PaymentStatus   `json:"status" db:",default"`
	Amount          numeric.Decimal `json:"amount"`
	Reference       *string         `json:"reference"`
	Notes           *string         `json:"notes"`
	ReceivedOn      date.Date       `json:"received_on"`
	ReceiptNumber   *string         `json:"receipt_number"`
	RefundOfID      *int64          `json:"refund_of_id"`
	RefundNumber    *string         `json:"refund_number"`
	RefundReason    *string         `json:"refund_reason"`
	Voided          bool            `json:"voided"`
	FolioLineID     int64           `json:"folio_line_id"`
	SurchargeLineID *int64          `json:"surcharge_line_id"`
	ReceivedBy      *int64          `json:"received_by"`
	ReceivedAt      time.Time       `json:"received_at"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	Folio     *Folio     `json:"folio,omitzero" model:"belongs_to"`
	FolioLine *FolioLine `json:"folio_line,omitzero" model:"belongs_to"`
}

func (p Payment) DocumentNumber() string {
	if p.ReceiptNumber != nil {
		return *p.ReceiptNumber
	}
	if p.RefundNumber != nil {
		return *p.RefundNumber
	}
	return ""
}
