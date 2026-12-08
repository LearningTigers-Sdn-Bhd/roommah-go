package models

type AgentReminderStage string

const (
	AgentReminderAll     AgentReminderStage = "all"
	AgentReminderDeposit AgentReminderStage = "deposit"
	AgentReminderBalance AgentReminderStage = "balance"
	AgentReminderFull    AgentReminderStage = "full"
)

type AgentReminderKind string

const (
	AgentReminderSchedule AgentReminderKind = "schedule"
	AgentReminderUpcoming AgentReminderKind = "reminder"
	AgentReminderOverdue  AgentReminderKind = "overdue"
)
