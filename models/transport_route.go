package models

import "time"

// TransportRoute is where guests travel between, both ways, with its default fares and vehicle.
type TransportRoute struct {
	ID                    int64         `json:"id"`
	PropertyID            int64         `json:"-"`
	Mode                  TransportMode `json:"mode"`
	Name                  string        `json:"name"`
	Place                 string        `json:"place"`
	Minutes               *int          `json:"minutes"`
	Seats                 *int          `json:"seats"`
	PerPersonChargeItemID *int64        `json:"per_person_charge_item_id"`
	PrivateChargeItemID   *int64        `json:"private_charge_item_id"`
	DefaultVehicleID      *int64        `json:"default_vehicle_id"`
	ArchivedAt            *time.Time    `json:"-"`
	Active                bool          `json:"active"`
	CreatedAt             time.Time     `json:"-"`
	UpdatedAt             time.Time     `json:"-"`
}
