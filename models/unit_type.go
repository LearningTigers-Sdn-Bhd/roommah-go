package models

import "time"

type UnitType struct {
	ID            int64      `json:"id"`
	PropertyID    int64      `json:"property_id"`
	Name          string     `json:"name"`
	MaxAdults     int        `json:"max_adults" db:",default"`
	BaseOccupancy int        `json:"base_occupancy" db:",default"`
	ArchivedAt    *time.Time `json:"archived_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Property *Property `json:"property,omitzero" model:"belongs_to"`
	Units    []Unit    `json:"units,omitzero" model:"has_many"`
}
