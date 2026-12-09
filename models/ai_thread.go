package models

import "time"

type AIThreadStatus string

const (
	AIThreadOpen      AIThreadStatus = "open"
	AIThreadEscalated AIThreadStatus = "escalated"
	AIThreadClosed    AIThreadStatus = "closed"
)

func (s AIThreadStatus) Label() string {
	switch s {
	case AIThreadOpen:
		return "Open"
	case AIThreadEscalated:
		return "Handed over"
	case AIThreadClosed:
		return "Closed"
	default:
		return string(s)
	}
}

func (s AIThreadStatus) Tone() Tone {
	switch s {
	case AIThreadOpen:
		return ToneInfo
	case AIThreadEscalated:
		return ToneWarning
	case AIThreadClosed:
		return ToneNeutral
	default:
		return ToneNeutral
	}
}

func (s AIThreadStatus) CanTransitionTo(next AIThreadStatus) bool {
	switch s {
	case AIThreadOpen:
		return next == AIThreadEscalated || next == AIThreadClosed
	case AIThreadEscalated:
		return next == AIThreadOpen || next == AIThreadClosed
	default:
		return false
	}
}

type AIThread struct {
	ID                  string         `json:"id" db:",uuid"`
	PropertyID          int64          `json:"property_id"`
	Place               AIPlace        `json:"place"`
	Status              AIThreadStatus `json:"status" db:",default"`
	StayID              *int64         `json:"stay_id"`
	UserID              *int64         `json:"user_id"`
	AIConnectionID      *int64         `json:"ai_connection_id" db:"ai_connection_id"`
	ExternalRefHash     *string        `json:"-" db:"external_ref_hash"`
	Channel             *AIChannel     `json:"channel"`
	GuestName           *string        `json:"guest_name"`
	GuestPhoneEncrypted *string        `json:"-" db:"guest_phone_encrypted"`
	Language            *string        `json:"language"`
	EscalatedAt         *time.Time     `json:"escalated_at"`
	HandoverSummary     *string        `json:"handover_summary"`
	ResolvedAt          *time.Time     `json:"resolved_at"`
	ResolvedByUserID    *int64         `json:"resolved_by_user_id"`
	LastMessageAt       time.Time      `json:"last_message_at" db:",default"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
}

func (AIThread) TableName() string {
	return "ai_threads"
}
