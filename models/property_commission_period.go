package models

import (
	"time"

	"go.laravel.com/date"
)

type PropertyCommissionPeriod struct {
	ID          int64             `json:"id"`
	PropertyID  int64             `json:"property_id"`
	Service     CommissionService `json:"service"`
	StartsOn    date.Date         `json:"starts_on"`
	EndsOn      *date.Date        `json:"ends_on"`
	CancelledAt *time.Time        `json:"cancelled_at"`
	CreatedBy   *int64            `json:"-"`
}
