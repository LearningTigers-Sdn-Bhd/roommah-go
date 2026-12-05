package models

import "time"

type BookingContentKind string

const (
	BookingAmenity BookingContentKind = "amenity"
	BookingNearby  BookingContentKind = "nearby"
)

func BookingContentOptions() []EnumOption {
	return []EnumOption{
		{Value: string(BookingAmenity), Label: "Amenity"},
		{Value: string(BookingNearby), Label: "Nearby place"},
	}
}

type BookingContent struct {
	ID          int64              `json:"id"`
	PropertyID  int64              `json:"-"`
	Kind        BookingContentKind `json:"kind"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	URL         string             `json:"url"`
	Active      bool               `json:"active"`
	CreatedAt   time.Time          `json:"-"`
	UpdatedAt   time.Time          `json:"-"`
}
