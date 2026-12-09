package models

import (
	"time"

	"go.laravel.com/date"
)

type FacilityGuide struct {
	ID         int64      `json:"id"`
	PropertyID int64      `json:"property_id"`
	Name       string     `json:"name"`
	Phone      *string    `json:"phone"`
	Active     bool       `json:"active" db:",default"`
	DeletedAt  *time.Time `json:"-"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type FacilityBoat struct {
	ID         int64      `json:"id"`
	PropertyID int64      `json:"property_id"`
	Name       string     `json:"name"`
	Seats      *int       `json:"seats"`
	Active     bool       `json:"active" db:",default"`
	DeletedAt  *time.Time `json:"-"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// FacilitySlotCrew is the guide and boat of one activity on one date at one time.
type FacilitySlotCrew struct {
	ID              int64     `json:"id"`
	PropertyID      int64     `json:"property_id"`
	FacilityID      int64     `json:"facility_id"`
	SlotDate        date.Date `json:"slot_date"`
	StartsAt        string    `json:"starts_at"`
	EndsAt          string    `json:"ends_at"`
	FacilityGuideID *int64    `json:"facility_guide_id"`
	FacilityBoatID  *int64    `json:"facility_boat_id"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
