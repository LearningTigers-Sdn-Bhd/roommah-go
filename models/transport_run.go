package models

import (
	"time"

	"go.laravel.com/date"
)

// TransportRun is one real trip on one date: a sailing, an extra trip, a van run or a job.
type TransportRun struct {
	ID          int64               `json:"id"`
	PropertyID  int64               `json:"-"`
	Mode        TransportMode       `json:"mode"`
	Date        date.Date           `json:"date"`
	Kind        RunKind             `json:"kind"`
	Direction   *TransportDirection `json:"direction"`
	DepartureID *int64              `json:"departure_id"`
	LeavesAt    *string             `json:"leaves_at"`
	ArrivesAt   *string             `json:"arrives_at"`
	PickupPoint *string             `json:"pickup_point"`
	VehicleID   *int64              `json:"vehicle_id"`
	JobType     *RunJobType         `json:"job_type"`
	Note        *string             `json:"note"`
	CancelledAt *time.Time          `json:"cancelled_at"`
	CancelledBy *int64              `json:"-"`
	DoneAt      *time.Time          `json:"done_at"`
	DoneBy      *int64              `json:"-"`
	CreatedAt   time.Time           `json:"-"`
	UpdatedAt   time.Time           `json:"-"`
}
