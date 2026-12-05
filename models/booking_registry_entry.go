package models

import "time"

type BookingRegistryKind string

const (
	BookingPropertyAmenity BookingRegistryKind = "property_amenity"
	BookingUnitAmenity     BookingRegistryKind = "unit_amenity"
	BookingNearbyPlace     BookingRegistryKind = "nearby"
)

type BookingRegistryStatus string

const (
	BookingRegistryApproved BookingRegistryStatus = "approved"
	BookingRegistryRetired  BookingRegistryStatus = "retired"
	BookingRegistryPending  BookingRegistryStatus = "pending"
	BookingRegistryRejected BookingRegistryStatus = "rejected"
)

func BookingRegistryKinds() []EnumOption {
	return []EnumOption{
		{Value: string(BookingPropertyAmenity), Label: "Property amenity"},
		{Value: string(BookingUnitAmenity), Label: "Unit amenity"},
		{Value: string(BookingNearbyPlace), Label: "Nearby place"},
	}
}

func BookingRegistryStatuses() []EnumOption {
	return []EnumOption{
		{Value: string(BookingRegistryApproved), Label: "Approved"},
		{Value: string(BookingRegistryRetired), Label: "Retired"},
		{Value: string(BookingRegistryPending), Label: "Pending"},
		{Value: string(BookingRegistryRejected), Label: "Rejected"},
	}
}

type BookingRegistryEntry struct {
	ID                   int64                 `json:"id"`
	Kind                 BookingRegistryKind   `json:"kind"`
	CategoryID           *int64                `json:"category_id"`
	ProposedByPropertyID *int64                `json:"proposed_by_property_id"`
	Name                 string                `json:"name"`
	URL                  string                `json:"url"`
	Status               BookingRegistryStatus `json:"status"`
	Position             int                   `json:"position"`
	CreatedAt            time.Time             `json:"-"`
	UpdatedAt            time.Time             `json:"-"`
}
