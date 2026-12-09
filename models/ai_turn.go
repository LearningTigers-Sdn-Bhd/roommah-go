package models

import "time"

type AITurn struct {
	ID                int64     `json:"id"`
	PropertyID        int64     `json:"property_id"`
	AIThreadID        string    `json:"ai_thread_id" db:"ai_thread_id"`
	Model             string    `json:"model"`
	InputTokens       int       `json:"input_tokens"`
	OutputTokens      int       `json:"output_tokens"`
	CachedInputTokens int       `json:"cached_input_tokens"`
	CostMicros        int64     `json:"cost_micros"`
	Outcome           AIOutcome `json:"outcome"`
	DurationMs        int       `json:"duration_ms"`
	StayID            *int64    `json:"stay_id"`
	CreatedAt         time.Time `json:"created_at"`
}

func (AITurn) TableName() string {
	return "ai_turns"
}
