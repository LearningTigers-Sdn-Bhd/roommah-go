package models

import (
	"time"

	"go.laravel.com/date"
)

type EventStatus string

const (
	EventTentative EventStatus = "tentative"
	EventConfirmed EventStatus = "confirmed"
	EventCompleted EventStatus = "completed"
	EventCancelled EventStatus = "cancelled"
)

func (s EventStatus) Label() string {
	switch s {
	case EventTentative:
		return "Tentative"
	case EventConfirmed:
		return "Confirmed"
	case EventCompleted:
		return "Completed"
	default:
		return "Cancelled"
	}
}

func (s EventStatus) Badge() Badge {
	tone := map[EventStatus]Tone{EventTentative: ToneWarning, EventConfirmed: ToneSuccess, EventCompleted: ToneInfo}[s]
	if tone == "" {
		tone = ToneNeutral
	}
	return Badge{Value: string(s), Label: s.Label(), Tone: tone}
}

func (s EventStatus) CanTransitionTo(next EventStatus) bool {
	switch s {
	case EventTentative:
		return next == EventConfirmed || next == EventCancelled
	case EventConfirmed:
		return next == EventCompleted || next == EventCancelled
	case EventCompleted:
		return next == EventConfirmed
	default:
		return false
	}
}

// Open events take bookings and edits.
func (s EventStatus) Open() bool { return s == EventTentative || s == EventConfirmed }

// BookingStatus is the status an event's facility bookings take.
func (s EventStatus) BookingStatus() FacilityBookingStatus {
	if s == EventTentative {
		return FacilityBookingTentative
	}
	return FacilityBookingConfirmed
}

func EventStatusOptions() []EnumOption {
	out := []EnumOption{}
	for _, s := range []EventStatus{EventTentative, EventConfirmed, EventCompleted, EventCancelled} {
		out = append(out, EnumOption{Value: string(s), Label: s.Label()})
	}
	return out
}

type Event struct {
	ID             int64       `json:"id"`
	PropertyID     int64       `json:"property_id"`
	Number         string      `json:"number"`
	Name           string      `json:"name"`
	PayerGuestID   *int64      `json:"payer_guest_id"`
	PayerCompanyID *int64      `json:"payer_company_id"`
	StartsOn       date.Date   `json:"starts_on"`
	EndsOn         date.Date   `json:"ends_on"`
	Status         EventStatus `json:"status"`
	Notes          *string     `json:"notes"`
	CancelledAt    *time.Time  `json:"cancelled_at"`
	CancelledBy    *int64      `json:"cancelled_by"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
}
