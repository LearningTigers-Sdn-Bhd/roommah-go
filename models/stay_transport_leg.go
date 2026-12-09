package models

import "time"

// StayTransportLeg is one stay travelling one way in one mode. Its date is the stay's arrival (in) or departure (out).
// Time is the road pick-up or the charter/own-boat time; a scheduled boat reads its time from its sailing.
type StayTransportLeg struct {
	ID           int64               `json:"id"`
	PropertyID   int64               `json:"-"`
	StayID       int64               `json:"stay_id"`
	Mode         TransportMode       `json:"mode"`
	Direction    TransportDirection  `json:"direction"`
	ChargeType   TransportChargeType `json:"charge_type"`
	RouteID      *int64              `json:"route_id"`
	DepartureID  *int64              `json:"departure_id"`
	RunID        *int64              `json:"run_id"`
	Time         *string             `json:"time"`
	FlightNumber *string             `json:"flight_number"`
	Bags         *int                `json:"bags"`
	Note         *string             `json:"note"`
	TickedAt     *time.Time          `json:"ticked_at"`
	TickedBy     *int64              `json:"-"`
	CreatedAt    time.Time           `json:"-"`
	UpdatedAt    time.Time           `json:"-"`
}
