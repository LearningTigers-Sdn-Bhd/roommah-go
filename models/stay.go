package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type StayStatus string

const (
	StayConfirmed  StayStatus = "confirmed"
	StayCheckedIn  StayStatus = "checked_in"
	StayCheckedOut StayStatus = "checked_out"
	StayCancelled  StayStatus = "cancelled"
	StayNoShow     StayStatus = "no_show"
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
	case StayNoShow:
		return "No-show"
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
	case StayCancelled, StayNoShow:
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
		return next == StayCheckedIn || next == StayCancelled || next == StayNoShow
	case StayCheckedIn:
		return next == StayCheckedOut
	case StayCancelled, StayNoShow:
		return next == StayConfirmed
	default:
		return false
	}
}

type Stay struct {
	StayType                  StayType         `json:"stay_type" db:",default"`
	DayUseStart               *int             `json:"day_use_start"`
	DayUseEnd                 *int             `json:"day_use_end"`
	DayUseVacated             *int             `json:"day_use_vacated"`
	DayUseAmount              *numeric.Decimal `json:"day_use_amount"`
	DayUseOverride            bool             `json:"day_use_override" db:",default"`
	FreeStayKind              FreeStayKind     `json:"free_stay_kind" db:",default"`
	OwnerUseOwnerID           *int64           `json:"-"`
	TestBooking               bool             `json:"test_booking" db:",default"`
	ID                        int64            `json:"id"`
	PropertyID                int64            `json:"property_id"`
	Reference                 string           `json:"reference"`
	ShortCode                 *string          `json:"short_code"`
	GuestID                   int64            `json:"guest_id"`
	StayGroupID               *int64           `json:"stay_group_id"`
	DiscountID                *int64           `json:"discount_id"`
	UnitTypeID                int64            `json:"unit_type_id"`
	UnitID                    *int64           `json:"unit_id"`
	BedID                     *int64           `json:"bed_id"`
	WholeUnitID               *int64           `json:"whole_unit_id"`
	Overbooked                bool             `json:"overbooked" db:",default"`
	RatePlanID                int64            `json:"rate_plan_id"`
	BookingSourceID           *int64           `json:"booking_source_id"`
	MarketSegmentID           *int64           `json:"market_segment_id"`
	SalesPersonID             *int64           `json:"sales_person_id"`
	ExternalReference         *string          `json:"external_reference"`
	ArrivalDate               date.Date        `json:"arrival_date"`
	DepartureDate             date.Date        `json:"departure_date"`
	Adults                    int              `json:"adults"`
	Children                  int              `json:"children" db:",default"`
	Status                    StayStatus       `json:"status" db:",default"`
	LateArrivalExpected       bool             `json:"late_arrival_expected"`
	Notes                     *string          `json:"notes"`
	RestrictionOverrideReason *string          `json:"restriction_override_reason"`
	CheckedInAt               *time.Time       `json:"checked_in_at"`
	KioskCheckedInByID        *int64           `json:"-"`
	KioskCheckedInAt          *time.Time       `json:"-"`
	ConciergeWalkInKey        *string          `json:"-"`
	KioskWalkInKioskID        *int64           `json:"-"`
	KioskWalkInExpiresAt      *time.Time       `json:"-"`
	KioskWalkInReleasedAt     *time.Time       `json:"-"`
	CheckedOutAt              *time.Time       `json:"checked_out_at"`
	CancelledAt               *time.Time       `json:"cancelled_at"`
	CreatedBy                 *int64           `json:"created_by"`
	CreatedAt                 time.Time        `json:"created_at"`
	UpdatedAt                 time.Time        `json:"updated_at"`

	Property      *Property      `json:"property,omitzero" model:"belongs_to"`
	Guest         *Guest         `json:"guest,omitzero" model:"belongs_to"`
	UnitType      *UnitType      `json:"unit_type,omitzero" model:"belongs_to"`
	Unit          *Unit          `json:"unit,omitzero" model:"belongs_to"`
	Bed           *Bed           `json:"bed,omitzero" model:"belongs_to"`
	WholeUnit     *Unit          `json:"whole_unit,omitzero" model:"belongs_to" fk:"whole_unit_id"`
	RatePlan      *RatePlan      `json:"rate_plan,omitzero" model:"belongs_to"`
	BookingSource *BookingSource `json:"booking_source,omitzero" model:"belongs_to"`
	MarketSegment *MarketSegment `json:"market_segment,omitzero" model:"belongs_to"`
	Nights        []StayNight    `json:"nights,omitzero" model:"has_many"`
}
