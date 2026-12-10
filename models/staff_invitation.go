package models

import "time"

type StaffInvitation struct {
	ID         int64      `json:"id"`
	PropertyID int64      `json:"property_id"`
	Email      string     `json:"email"`
	Name       *string    `json:"name"`
	RoleID     int64      `json:"role_id"`
	TokenHash  string     `json:"-"`
	ExpiresAt  time.Time  `json:"expires_at"`
	LastSentAt time.Time  `json:"last_sent_at"`
	AcceptedAt *time.Time `json:"accepted_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
	InvitedBy  *int64     `json:"invited_by"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Role *Role `json:"role,omitzero" model:"belongs_to"`
}

func (i StaffInvitation) IsOpen() bool {
	return i.AcceptedAt == nil && i.RevokedAt == nil
}
