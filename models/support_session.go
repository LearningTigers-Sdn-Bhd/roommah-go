package models

import "time"

type SupportSession struct {
	ID                 int64      `json:"id"`
	AdminID            int64      `json:"admin_id"`
	StaffID            int64      `json:"staff_id"`
	PropertyID         int64      `json:"property_id"`
	Reason             string     `json:"reason"`
	StartedAt          time.Time  `json:"started_at"`
	ExpiresAt          time.Time  `json:"expires_at"`
	EndedAt            *time.Time `json:"ended_at"`
	OwnerEmailQueuedAt *time.Time `json:"-"`
}
