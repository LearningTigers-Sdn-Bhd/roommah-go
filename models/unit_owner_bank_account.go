package models

import (
	"strings"
	"time"
	"unicode"
)

type UnitOwnerBankAccount struct {
	ID                     int64     `json:"id"`
	PropertyID             int64     `json:"property_id"`
	UnitOwnerID            int64     `json:"unit_owner_id"`
	BankName               string    `json:"bank_name"`
	AccountName            string    `json:"account_name"`
	AccountNumberEncrypted string    `json:"-"`
	AccountNumberLast4     string    `json:"account_number_last4"`
	SwiftCode              *string   `json:"swift_code"`
	UpdatedBy              *int64    `json:"updated_by"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

func (a UnitOwnerBankAccount) MaskedAccountNumber() string {
	if a.AccountNumberLast4 == "" {
		return ""
	}
	return "••••" + a.AccountNumberLast4
}

func MaskBankAccountNumber(raw string) string {
	last4 := ExtractAccountLast4(raw)
	if last4 == "" {
		return ""
	}
	return "••••" + last4
}

func ExtractAccountLast4(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	clean := b.String()
	if len(clean) <= 4 {
		return clean
	}
	return clean[len(clean)-4:]
}
