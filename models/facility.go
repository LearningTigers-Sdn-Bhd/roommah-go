package models

import (
	"time"

	"go.laravel.com/numeric"
)

type FacilityKind string

const (
	FacilityKindActivity FacilityKind = "activity"
	FacilityKindFacility FacilityKind = "facility"
)

func (k FacilityKind) Valid() bool { return k == FacilityKindActivity || k == FacilityKindFacility }

func (k FacilityKind) Label() string {
	if k == FacilityKindActivity {
		return "Activity"
	}
	return "Facility"
}

// FacilityKindForBookedBy is the kind a facility gets when none is sent: Person is an activity, Item a facility.
func FacilityKindForBookedBy(b FacilityBookedBy) FacilityKind {
	if b == FacilityByPerson {
		return FacilityKindActivity
	}
	return FacilityKindFacility
}

type FacilityBookedBy string

const (
	FacilityByItem   FacilityBookedBy = "item"
	FacilityByPerson FacilityBookedBy = "person"
)

func (b FacilityBookedBy) Valid() bool { return b == FacilityByItem || b == FacilityByPerson }

func (b FacilityBookedBy) Label() string {
	if b == FacilityByPerson {
		return "Person"
	}
	return "Item"
}

func (b FacilityBookedBy) Description() string {
	if b == FacilityByPerson {
		return "People join until it is full."
	}
	return "A group takes one. Like a room."
}

// Unit is "item"/"items" or "person"/"people" for a count.
func (b FacilityBookedBy) Unit(count int) string {
	switch {
	case b == FacilityByPerson && count == 1:
		return "person"
	case b == FacilityByPerson:
		return "people"
	case count == 1:
		return "item"
	default:
		return "items"
	}
}

func FacilityBookedByOptions() []EnumOption {
	return []EnumOption{
		{Value: string(FacilityByItem), Label: FacilityByItem.Label()},
		{Value: string(FacilityByPerson), Label: FacilityByPerson.Label()},
	}
}

type Facility struct {
	ID            int64             `json:"id"`
	PropertyID    int64             `json:"property_id"`
	Kind          FacilityKind      `json:"kind"`
	Name          string            `json:"name"`
	BookedBy      FacilityBookedBy  `json:"booked_by"`
	Capacity      int               `json:"capacity"`
	ChargeItemID  int64             `json:"charge_item_id"`
	RateBasis     FacilityRateBasis `json:"rate_basis"`
	PrivateAmount *numeric.Decimal  `json:"private_amount"`
	NeedsGuide    bool              `json:"needs_guide"`
	NeedsBoat     bool              `json:"needs_boat"`
	Position      int               `json:"position"`
	ArchivedAt    *time.Time        `json:"-"`
	Active        bool              `json:"active"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`

	ChargeItem *ChargeItem       `json:"charge_item,omitzero" model:"belongs_to"`
	Sessions   []FacilitySession `json:"sessions,omitzero" model:"has_many"`
}

type FacilitySession struct {
	ID         int64     `json:"id"`
	PropertyID int64     `json:"property_id"`
	FacilityID int64     `json:"facility_id"`
	StartsAt   string    `json:"starts_at"`
	EndsAt     string    `json:"ends_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
