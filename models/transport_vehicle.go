package models

import "time"

// TransportVehicle is a boat or a van. Facilities may reuse boat rows later, so it holds no transport-only columns.
type TransportVehicle struct {
	ID           int64         `json:"id"`
	PropertyID   int64         `json:"-"`
	Mode         TransportMode `json:"mode"`
	Name         string        `json:"name"`
	Registration *string       `json:"registration"`
	Seats        *int          `json:"seats"`
	ArchivedAt   *time.Time    `json:"-"`
	Active       bool          `json:"active"`
	CreatedAt    time.Time     `json:"-"`
	UpdatedAt    time.Time     `json:"-"`
}
