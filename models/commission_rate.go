package models

import (
	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type CommissionService string

const (
	CommissionBookingEngine  CommissionService = "booking_engine"
	CommissionChannelManager CommissionService = "channel_manager"
)

func (s CommissionService) Label() string {
	switch s {
	case CommissionBookingEngine:
		return "Booking engine"
	case CommissionChannelManager:
		return "Channel manager"
	default:
		return string(s)
	}
}

func (s CommissionService) Valid() bool {
	return s == CommissionBookingEngine || s == CommissionChannelManager
}

type CommissionRate struct {
	ID            int64             `json:"id"`
	Service       CommissionService `json:"service"`
	EffectiveFrom date.Date         `json:"effective_from"`
	Rate          numeric.Decimal   `json:"rate"`
	CreatedBy     *int64            `json:"-"`
}
