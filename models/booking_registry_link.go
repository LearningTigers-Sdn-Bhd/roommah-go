package models

import "time"

type BookingRegistryLink struct {
	ID          int64     `json:"-"`
	PropertyID  int64     `json:"-"`
	UnitTypeID  *int64    `json:"-"`
	EntryID     int64     `json:"entry_id"`
	Active      bool      `json:"active"`
	DisplayName string    `json:"display_name"`
	Description string    `json:"description"`
	Position    int       `json:"position"`
	CreatedAt   time.Time `json:"-"`
	UpdatedAt   time.Time `json:"-"`
}
