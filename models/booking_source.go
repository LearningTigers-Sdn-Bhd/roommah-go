package models

import (
	"time"

	"go.laravel.com/numeric"
)

type BookingSourceType string

const (
	SourceDirect        BookingSourceType = "direct"
	SourceOTA           BookingSourceType = "ota"
	SourceCompany       BookingSourceType = "company"
	SourceWalkIn        BookingSourceType = "walk_in"
	SourceBookingEngine BookingSourceType = "booking_engine"
)

func (t BookingSourceType) Label() string {
	switch t {
	case SourceDirect:
		return "Direct"
	case SourceOTA:
		return "OTA"
	case SourceCompany:
		return "Company / Travel agent"
	case SourceWalkIn:
		return "Walk-in"
	case SourceBookingEngine:
		return "Booking Engine"
	default:
		return string(t)
	}
}

func (t BookingSourceType) RequiresExternalReference() bool {
	return t == SourceOTA
}

func (t BookingSourceType) StaffCanCreate() bool {
	return t == SourceDirect || t == SourceOTA
}

type BookingSource struct {
	ID                   int64             `json:"id"`
	PropertyID           int64             `json:"property_id"`
	Name                 string            `json:"name"`
	Type                 BookingSourceType `json:"type"`
	OTACommissionPercent numeric.Decimal   `json:"ota_commission_percent" db:",default"`
	IsSystem             bool              `json:"is_system" db:",default"`
	IsActive             bool              `json:"is_active" db:",default"`
	SortOrder            int               `json:"sort_order" db:",default"`
	BadgeIcon            *string           `json:"badge_icon"`
	BadgeLetters         *string           `json:"badge_letters"`
	BadgeColor           string            `json:"badge_color" db:",default"`
	DeletedAt            *time.Time        `json:"deleted_at"`
	CreatedAt            time.Time         `json:"created_at"`
	UpdatedAt            time.Time         `json:"updated_at"`
}
