package models

import "time"

type AIThread struct {
	ID               string         `json:"id" db:",uuid"`
	PropertyID       int64          `json:"property_id"`
	Place            AIPlace        `json:"place"`
	Language         *string        `json:"language"`
	Status           AIThreadStatus `json:"status" db:",default"`
	StayID           *int64         `json:"stay_id"`
	UserID           *int64         `json:"user_id"`
	EscalatedAt      *time.Time     `json:"escalated_at"`
	HandoverSummary  *string        `json:"handover_summary"`
	ResolvedAt       *time.Time     `json:"resolved_at"`
	ResolvedByUserID *int64         `json:"resolved_by_user_id"`
	BookingClientID  *int64         `json:"-"`
	AIConnectionID   *int64         `json:"-" db:"ai_connection_id"`
	AIContactID      *int64         `json:"ai_contact_id" db:"ai_contact_id"`
	ExternalRefHash  *string        `json:"-"`
	LastMessageAt    time.Time      `json:"last_message_at" db:",default"`
}

func (AIThread) TableName() string {
	return "ai_threads"
}
