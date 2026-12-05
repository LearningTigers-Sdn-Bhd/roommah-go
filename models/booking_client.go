package models

import "time"

type BookingClient struct {
	ID          int64      `json:"-"`
	PropertyID  int64      `json:"-"`
	TokenDigest string     `json:"-"`
	RevokedAt   *time.Time `json:"-"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"-"`
}
