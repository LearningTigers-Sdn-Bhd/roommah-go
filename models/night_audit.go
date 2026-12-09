package models

import "time"

type AuditTrigger string

const (
	AuditTriggerScheduled AuditTrigger = "scheduled"
	AuditTriggerManual    AuditTrigger = "manual"
)

type AuditStatus string

const (
	AuditStatusRunning   AuditStatus = "running"
	AuditStatusCompleted AuditStatus = "completed"
	AuditStatusFailed    AuditStatus = "failed"
)

type AuditStepStatus string

const (
	AuditStepRunning   AuditStepStatus = "running"
	AuditStepCompleted AuditStepStatus = "completed"
	AuditStepFailed    AuditStepStatus = "failed"
)

type NightAudit struct {
	ID             int64        `json:"id"`
	PropertyID     int64        `json:"property_id"`
	BusinessDateID int64        `json:"business_date_id"`
	Trigger        AuditTrigger `json:"trigger"`
	Status         AuditStatus  `json:"status"`
	StartedAt      time.Time    `json:"started_at"`
	CompletedAt    *time.Time   `json:"completed_at"`
	RunBy          *int64       `json:"run_by"`
	Forced         bool         `json:"forced"`
	ForceReason    *string      `json:"force_reason"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`

	BusinessDate *BusinessDate         `json:"business_date,omitzero" model:"belongs_to"`
	Steps        []NightAuditStep      `json:"steps,omitzero" model:"has_many"`
	Exceptions   []NightAuditException `json:"exceptions,omitzero" model:"has_many"`
}

type NightAuditStep struct {
	ID             int64           `json:"id"`
	PropertyID     int64           `json:"property_id"`
	NightAuditID   int64           `json:"night_audit_id"`
	Step           string          `json:"step"`
	Status         AuditStepStatus `json:"status"`
	ProcessedCount int             `json:"processed_count"`
	FailedCount    int             `json:"failed_count"`
	StartedAt      time.Time       `json:"started_at"`
	FinishedAt     *time.Time      `json:"finished_at"`
	ErrorMessage   *string         `json:"error_message"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

type NightAuditException struct {
	ID                int64      `json:"id"`
	PropertyID        int64      `json:"property_id"`
	NightAuditID      int64      `json:"night_audit_id"`
	Step              string     `json:"step"`
	StayID            *int64     `json:"stay_id"`
	FacilityBookingID *int64     `json:"facility_booking_id"`
	Type              string     `json:"type"`
	Message           string     `json:"message"`
	ResolvedAt        *time.Time `json:"resolved_at"`
	ResolvedBy        *int64     `json:"resolved_by"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}
