package models

import "time"

type PartnerInvitation struct {
	ID         int64      `json:"id"`
	PartnerID  int64      `json:"partner_id"`
	Email      string     `json:"email"`
	TokenHash  string     `json:"-"`
	ExpiresAt  time.Time  `json:"expires_at"`
	AcceptedAt *time.Time `json:"accepted_at"`
	CreatedAt  time.Time  `json:"created_at"`
}
