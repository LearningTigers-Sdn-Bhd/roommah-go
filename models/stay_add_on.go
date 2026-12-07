package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type StayAddOn struct {
	ID           int64           `json:"id"`
	StayID       int64           `json:"stay_id"`
	ChargeItemID int64           `json:"charge_item_id"`
	AgeGroupID   *int64          `json:"age_group_id"`
	Quantity     int             `json:"quantity"`
	UnitAmount   numeric.Decimal `json:"unit_amount"`
	ServiceDate  *date.Date      `json:"service_date"`
	FolioLineID  *int64          `json:"folio_line_id"`
	Nightly      bool            `json:"nightly"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}
