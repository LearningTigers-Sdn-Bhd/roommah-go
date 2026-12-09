package models

import "time"

type AITurn struct {
	ID                int64     `json:"id"`
	PropertyID        int64     `json:"property_id"`
	AIThreadID        string    `json:"ai_thread_id" db:"ai_thread_id"`
	Place             AIPlace   `json:"place"`
	Language          *string   `json:"language"`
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

type AITurnTool struct {
	ID        int64  `json:"id"`
	AITurnID  int64  `json:"ai_turn_id" db:"ai_turn_id"`
	Tool      AITool `json:"tool"`
	Succeeded bool   `json:"succeeded"`
}

func (AITurnTool) TableName() string {
	return "ai_turn_tools"
}
