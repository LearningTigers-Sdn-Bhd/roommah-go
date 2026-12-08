package models

import "time"

type CompanyUser struct {
	ID         int64             `json:"id"`
	PropertyID int64             `json:"property_id"`
	CompanyID  int64             `json:"company_id"`
	UserID     int64             `json:"user_id"`
	Status     CompanyUserStatus `json:"status"`
	InvitedBy  int64             `json:"invited_by"`
	LastSentAt *time.Time        `json:"last_sent_at"`
	AcceptedAt *time.Time        `json:"accepted_at"`
	RevokedAt  *time.Time        `json:"revoked_at"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`

	User *User `json:"-" model:"belongs_to"`
}
