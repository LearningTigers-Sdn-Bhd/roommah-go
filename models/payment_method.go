package models

import (
	"time"

	"go.laravel.com/numeric"
)

type PaymentMethodType string

const (
	MethodCash         PaymentMethodType = "cash"
	MethodCard         PaymentMethodType = "card"
	MethodBankTransfer PaymentMethodType = "bank_transfer"
	MethodEWallet      PaymentMethodType = "e_wallet"
	MethodOtaCollected PaymentMethodType = "ota_collected"
	MethodDirectBill   PaymentMethodType = "direct_bill"
	MethodOldSystem    PaymentMethodType = "old_system"
)

func (t PaymentMethodType) Category() TransactionCategory {
	switch t {
	case MethodCash:
		return CatCash
	case MethodCard:
		return CatCard
	case MethodBankTransfer:
		return CatBankTransfer
	case MethodEWallet:
		return CatEWallet
	case MethodOtaCollected:
		return CatOtaCollected
	case MethodDirectBill:
		return CatDirectBill
	default:
		return CatOther
	}
}

func (t PaymentMethodType) AddableByStaff() bool {
	return t == MethodCash || t == MethodCard || t == MethodBankTransfer || t == MethodEWallet
}

func (t PaymentMethodType) RequiresReferenceByDefault() bool {
	return t == MethodCard || t == MethodBankTransfer || t == MethodEWallet || t == MethodOldSystem
}

func AddablePaymentMethodOptions() []EnumOption {
	return []EnumOption{
		{Value: string(MethodCash), Label: "Cash"},
		{Value: string(MethodCard), Label: "Card"},
		{Value: string(MethodBankTransfer), Label: "Bank transfer"},
		{Value: string(MethodEWallet), Label: "E-wallet"},
	}
}

type SurchargeType string

const (
	SurchargeNone    SurchargeType = "none"
	SurchargeFixed   SurchargeType = "fixed"
	SurchargePercent SurchargeType = "percent"
)

type PaymentMethodConfig struct {
	ID                    int64             `json:"id"`
	PropertyID            int64             `json:"property_id"`
	TransactionCodeID     int64             `json:"transaction_code_id"`
	Name                  string            `json:"name"`
	Type                  PaymentMethodType `json:"type"`
	SurchargeType         SurchargeType     `json:"surcharge_type" db:",default"`
	SurchargeValue        numeric.Decimal   `json:"surcharge_value" db:",default"`
	SurchargeChargeItemID *int64            `json:"surcharge_charge_item_id"`
	RequiresReference     bool              `json:"requires_reference" db:",default"`
	Position              int               `json:"position" db:",default"`
	Active                bool              `json:"active" db:",default"`
	CreatedAt             time.Time         `json:"created_at"`
	UpdatedAt             time.Time         `json:"updated_at"`

	TransactionCode *TransactionCode `json:"transaction_code,omitzero" model:"belongs_to"`
}

func (PaymentMethodConfig) TableName() string {
	return "payment_methods"
}
