package models

import "time"

type AIContact struct {
	ID              int64     `json:"id"`
	PropertyID      int64     `json:"-"`
	Channel         AIChannel `json:"channel"`
	ExternalRefHash string    `json:"-"`
	Name            *string   `json:"name"`
	PhoneEncrypted  *string   `json:"-"`
	GuestID         *int64    `json:"guest_id"`
	FirstSeenAt     time.Time `json:"first_seen_at"`
	LastSeenAt      time.Time `json:"last_seen_at"`
}

func (AIContact) TableName() string {
	return "ai_contacts"
}
