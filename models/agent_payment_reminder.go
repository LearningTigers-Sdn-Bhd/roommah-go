package models

import "time"

type AgentPaymentReminder struct {
	ID          int64
	PropertyID  int64
	StayGroupID int64
	Stage       AgentReminderStage
	Kind        AgentReminderKind
	SentAt      time.Time
	CreatedAt   time.Time
}
