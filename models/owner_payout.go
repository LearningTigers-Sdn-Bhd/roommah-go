package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

type OwnerPayoutMethod string

const (
	PayoutBankTransfer OwnerPayoutMethod = "bank_transfer"
	PayoutCash         OwnerPayoutMethod = "cash"
	PayoutCheque       OwnerPayoutMethod = "cheque"
	PayoutOther        OwnerPayoutMethod = "other"
)

func (m OwnerPayoutMethod) Label() string {
	switch m {
	case PayoutBankTransfer:
		return "Bank transfer"
	case PayoutCash:
		return "Cash"
	case PayoutCheque:
		return "Cheque"
	case PayoutOther:
		return "Other"
	default:
		return string(m)
	}
}

func IsValidOwnerPayoutMethod(m OwnerPayoutMethod) bool {
	switch m {
	case PayoutBankTransfer, PayoutCash, PayoutCheque, PayoutOther:
		return true
	default:
		return false
	}
}

func OwnerPayoutMethodOptions() []EnumOption {
	return []EnumOption{
		{Value: string(PayoutBankTransfer), Label: PayoutBankTransfer.Label()},
		{Value: string(PayoutCash), Label: PayoutCash.Label()},
		{Value: string(PayoutCheque), Label: PayoutCheque.Label()},
		{Value: string(PayoutOther), Label: PayoutOther.Label()},
	}
}

type OwnerPayoutBankSnapshot struct {
	BankName            string  `json:"bankName"`
	AccountName         string  `json:"accountName"`
	AccountNumberMasked string  `json:"accountNumberMasked"`
	SwiftCode           *string `json:"swiftCode"`
}

type OwnerPayout struct {
	ID               int64                             `json:"id"`
	PropertyID       int64                             `json:"property_id"`
	UnitOwnerID      int64                             `json:"unit_owner_id"`
	OwnerStatementID int64                             `json:"owner_statement_id"`
	Month            date.Date                         `json:"month"`
	Number           string                            `json:"number"`
	Amount           numeric.Decimal                   `json:"amount"`
	PaidOn           date.Date                         `json:"paid_on"`
	Method           OwnerPayoutMethod                 `json:"method"`
	Reference        *string                           `json:"reference"`
	Notes            *string                           `json:"notes"`
	BankSnapshot     db.JSON[*OwnerPayoutBankSnapshot] `json:"bank_snapshot"`
	IdempotencyKey   string                            `json:"idempotency_key"`
	RecordedBy       *int64                            `json:"recorded_by"`
	CreatedAt        time.Time                         `json:"created_at"`
}
