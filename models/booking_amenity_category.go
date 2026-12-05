package models

import "time"

type BookingAmenityCategory struct {
	ID        int64               `json:"id"`
	Kind      BookingRegistryKind `json:"kind"`
	Name      string              `json:"name"`
	Position  int                 `json:"position"`
	CreatedAt time.Time           `json:"-"`
	UpdatedAt time.Time           `json:"-"`
}
