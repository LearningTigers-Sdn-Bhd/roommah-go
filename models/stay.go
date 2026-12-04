package models

import (
	"time"

	"go.laravel.com/date"
)

type StayStatus string

const (
	StayConfirmed  StayStatus = "confirmed"
	StayCheckedIn  StayStatus = "checked_in"
	StayCheckedOut StayStatus = "checked_out"
	StayCancelled  StayStatus = "cancelled"
)

func (s StayStatus) Label() string {
	switch s {
	case StayConfirmed:
		return "Confirmed"
	case StayCheckedIn:
		return "Checked in"
	case StayCheckedOut:
		return "Checked out"
	case StayCancelled:
		return "Cancelled"
	default:
		return string(s)
	}
}

func (s StayStatus) Tone() Tone {
	switch s {
	case StayConfirmed:
		return ToneInfo
	case StayCheckedIn:
		return ToneSuccess
	case StayCheckedOut:
		return ToneNeutral
	case StayCancelled:
		return ToneDanger
	default:
		return ToneNeutral
	}
}

func (s StayStatus) Badge() Badge {
	return Badge{Value: string(s), Label: s.Label(), Tone: s.Tone()}
}

func (s StayStatus) HoldsInventory() bool {
	return s == StayConfirmed || s == StayCheckedIn || s == StayCheckedOut
}

func (s StayStatus) CanTransitionTo(next StayStatus) bool {
	switch s {
	case StayConfirmed:
		return next == StayCheckedIn || next == StayCancelled
	case StayCheckedIn:
		return next == StayCheckedOut
	case StayCancelled:
		return next == StayConfirmed
	default:
		return false
	}
}

type Stay struct {
	ID            int64      `json:"id"`
	PropertyID    int64      `json:"property_id"`
	Reference     string     `json:"reference"`
	GuestID       int64      `json:"guest_id"`
	UnitTypeID    int64      `json:"unit_type_id"`
	UnitID        int64      `json:"unit_id"`
	RatePlanID    int64      `json:"rate_plan_id"`
	ArrivalDate   date.Date  `json:"arrival_date"`
	DepartureDate date.Date  `json:"departure_date"`
	Adults        int        `json:"adults" db:",default"`
	Status        StayStatus `json:"status" db:",default"`
	Notes         *string    `json:"notes"`
	CreatedBy     *int64     `json:"created_by"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Property *Property   `json:"property,omitzero" model:"belongs_to"`
	Guest    *Guest      `json:"guest,omitzero" model:"belongs_to"`
	UnitType *UnitType   `json:"unit_type,omitzero" model:"belongs_to"`
	Unit     *Unit       `json:"unit,omitzero" model:"belongs_to"`
	RatePlan *RatePlan   `json:"rate_plan,omitzero" model:"belongs_to"`
	Nights   []StayNight `json:"nights,omitzero" model:"has_many"`
}
