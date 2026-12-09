package models

import "time"

// TransportDeparture is one timetable slot of a boat route. Null seats, fare and boat mean the route's.
type TransportDeparture struct {
	ID               int64              `json:"id"`
	PropertyID       int64              `json:"-"`
	RouteID          int64              `json:"route_id"`
	Direction        TransportDirection `json:"direction"`
	LeavesAt         string             `json:"leaves_at"`
	ArrivesAt        string             `json:"arrives_at"`
	PickupPoint      *string            `json:"pickup_point"`
	Seats            *int               `json:"seats"`
	ChargeItemID     *int64             `json:"charge_item_id"`
	DefaultVehicleID *int64             `json:"default_vehicle_id"`
	Active           bool               `json:"active"`
	CreatedAt        time.Time          `json:"-"`
	UpdatedAt        time.Time          `json:"-"`
}

// PropertyTime is the time at the property: arrival for a boat in, leaving for a boat out.
func (d TransportDeparture) PropertyTime() string {
	if d.Direction == DirectionIn {
		return d.ArrivesAt
	}
	return d.LeavesAt
}
