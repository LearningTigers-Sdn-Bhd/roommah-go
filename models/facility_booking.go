package models

import (
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type FacilityBookingStatus string

const (
	FacilityBookingTentative FacilityBookingStatus = "tentative"
	FacilityBookingConfirmed FacilityBookingStatus = "confirmed"
	FacilityBookingCancelled FacilityBookingStatus = "cancelled"
)

func (s FacilityBookingStatus) Label() string {
	switch s {
	case FacilityBookingTentative:
		return "Tentative"
	case FacilityBookingConfirmed:
		return "Confirmed"
	default:
		return "Cancelled"
	}
}

func (s FacilityBookingStatus) Badge() Badge {
	tone := map[FacilityBookingStatus]Tone{FacilityBookingTentative: ToneWarning, FacilityBookingConfirmed: ToneSuccess}[s]
	if tone == "" {
		tone = ToneNeutral
	}
	return Badge{Value: string(s), Label: s.Label(), Tone: tone}
}

func (s FacilityBookingStatus) Live() bool { return s != FacilityBookingCancelled }

// FacilityBookingSource is the folio line source type of a facility charge.
const FacilityBookingSource = "facility_booking"

type FacilityBooking struct {
	ID          int64                 `json:"id"`
	PropertyID  int64                 `json:"property_id"`
	FacilityID  int64                 `json:"facility_id"`
	EventID     *int64                `json:"event_id"`
	StayID      *int64                `json:"stay_id"`
	FolioID     int64                 `json:"folio_id"`
	BookingDate date.Date             `json:"booking_date"`
	StartsAt    string                `json:"starts_at"`
	EndsAt      string                `json:"ends_at"`
	Quantity    int                   `json:"quantity"`
	Children    int                   `json:"children" db:",default"`
	Private     bool                  `json:"private" db:",default"`
	UnitAmount  *numeric.Decimal      `json:"unit_amount"`
	Status      FacilityBookingStatus `json:"status"`
	Notes       *string               `json:"notes"`
	CreatedBy   *int64                `json:"created_by"`
	CancelledAt *time.Time            `json:"cancelled_at"`
	CancelledBy *int64                `json:"cancelled_by"`
	CreatedAt   time.Time             `json:"created_at"`
	UpdatedAt   time.Time             `json:"updated_at"`

	Facility *Facility `json:"facility,omitzero" model:"belongs_to"`
}

// PostingKey is the idempotency key of the booking's charge line.
func (b FacilityBooking) PostingKey() string { return "facility:" + strconv.FormatInt(b.ID, 10) }
