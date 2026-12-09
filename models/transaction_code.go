package models

import (
	"time"

	"go.laravel.com/date"
)

const DayUseRevenueKey = "day_use_revenue"

type TransactionCategory string

const (
	CatUnit         TransactionCategory = "unit"
	CatFee          TransactionCategory = "fee"
	CatCleaning     TransactionCategory = "cleaning"
	CatLaundry      TransactionCategory = "laundry"
	CatTransport    TransactionCategory = "transport"
	CatTax          TransactionCategory = "tax"
	CatDiscount     TransactionCategory = "discount"
	CatCash         TransactionCategory = "cash"
	CatCard         TransactionCategory = "card"
	CatBankTransfer TransactionCategory = "bank_transfer"
	CatEWallet      TransactionCategory = "e_wallet"
	CatOtaCollected TransactionCategory = "ota_collected"
	CatDirectBill   TransactionCategory = "direct_bill"
	CatRefund       TransactionCategory = "refund"
	CatAdjustment   TransactionCategory = "adjustment"
	CatOther        TransactionCategory = "other"
	CatFacility     TransactionCategory = "facility"
)

type TransactionCode struct {
	ID            int64               `json:"id"`
	PropertyID    int64               `json:"property_id"`
	SystemKey     *string             `json:"system_key"`
	Code          string              `json:"code"`
	Name          string              `json:"name"`
	Kind          TransactionKind     `json:"kind"`
	Category      TransactionCategory `json:"category"`
	GLAccountCode *string             `json:"gl_account_code"`
	IsSystem      bool                `json:"is_system" db:",default"`
	Active        bool                `json:"active" db:",default"`
	CreatedAt     time.Time           `json:"created_at"`
	UpdatedAt     time.Time           `json:"updated_at"`
}

type TransactionCodeVersion struct {
	ID                int64      `json:"id"`
	TransactionCodeID int64      `json:"transaction_code_id"`
	Code              string     `json:"code"`
	Name              string     `json:"name"`
	EffectiveFrom     *date.Date `json:"effective_from"`
	ChangedBy         *int64     `json:"changed_by"`
	CreatedAt         time.Time  `json:"created_at"`
}
