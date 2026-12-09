package models

import "time"

type KeyportPairingCode struct {
	ID         int64      `json:"id"`
	PropertyID int64      `json:"property_id"`
	CreatedBy  *int64     `json:"created_by"`
	DeviceID   *int64     `json:"device_id"`
	CodeHash   string     `json:"-"`
	ExpiresAt  time.Time  `json:"expires_at"`
	UsedAt     *time.Time `json:"used_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
