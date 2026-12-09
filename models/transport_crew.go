package models

import "time"

// TransportCrewMember is a skipper, boat crew or driver. Works for empty means own staff.
type TransportCrewMember struct {
	ID         int64      `json:"id"`
	PropertyID int64      `json:"-"`
	Name       string     `json:"name"`
	Phone      *string    `json:"phone"`
	WorksFor   *string    `json:"works_for"`
	ArchivedAt *time.Time `json:"-"`
	Active     bool       `json:"active"`
	CreatedAt  time.Time  `json:"-"`
	UpdatedAt  time.Time  `json:"-"`
}

func (TransportCrewMember) TableName() string { return "transport_crew" }
