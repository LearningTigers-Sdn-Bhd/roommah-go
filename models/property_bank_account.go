package models

import "time"

type PropertyBankAccount struct {
	ID            int64      `json:"id"`
	PropertyID    int64      `json:"-"`
	BankName      string     `json:"bank_name"`
	AccountName   string     `json:"account_name"`
	AccountNumber string     `json:"account_number"`
	SWIFTCode     *string    `json:"swift_code" db:"swift_code"`
	Position      int        `json:"-"`
	Active        bool       `json:"active"`
	CreatedAt     time.Time  `json:"-"`
	UpdatedAt     time.Time  `json:"-"`
	DeletedAt     *time.Time `json:"-"`

	Property *Property `json:"-" model:"belongs_to"`
}
