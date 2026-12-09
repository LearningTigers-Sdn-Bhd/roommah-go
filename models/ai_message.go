package models

import "time"

type AIMessageRole string

const (
	AIMessageUser      AIMessageRole = "user"
	AIMessageAssistant AIMessageRole = "assistant"
	AIMessageProvider  AIMessageRole = "provider"
)

type AIMessage struct {
	ID         int64         `json:"id"`
	PropertyID int64         `json:"-"`
	AIThreadID string        `json:"-"`
	Role       AIMessageRole `json:"role"`
	Content    string        `json:"content"`
	CreatedAt  time.Time     `json:"createdAt"`
}

func (AIMessage) TableName() string { return "ai_messages" }
