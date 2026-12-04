package models

import (
	"time"

	"go.laravel.com/date"
)

type CleaningTaskStatus string

const (
	CleaningPending    CleaningTaskStatus = "pending"
	CleaningInProgress CleaningTaskStatus = "in_progress"
	CleaningClean      CleaningTaskStatus = "clean"
	CleaningInspected  CleaningTaskStatus = "inspected"
)

func (s CleaningTaskStatus) Label() string {
	switch s {
	case CleaningPending:
		return "Dirty"
	case CleaningInProgress:
		return "In progress"
	case CleaningClean:
		return "Clean"
	case CleaningInspected:
		return "Inspected"
	default:
		return string(s)
	}
}

func (s CleaningTaskStatus) Tone() Tone {
	switch s {
	case CleaningPending:
		return ToneWarning
	case CleaningInProgress:
		return ToneInfo
	case CleaningClean:
		return ToneSuccess
	case CleaningInspected:
		return ToneInfo
	default:
		return ToneNeutral
	}
}

func (s CleaningTaskStatus) Badge() Badge {
	return Badge{Value: string(s), Label: s.Label(), Tone: s.Tone()}
}

func (s CleaningTaskStatus) CanTransitionTo(next CleaningTaskStatus) bool {
	if s == next {
		return true
	}
	switch s {
	case CleaningPending:
		return next == CleaningInProgress || next == CleaningClean
	case CleaningInProgress:
		return next == CleaningClean || next == CleaningPending
	case CleaningClean:
		return next == CleaningInspected || next == CleaningPending
	case CleaningInspected:
		return next == CleaningPending
	default:
		return false
	}
}

func (s CleaningTaskStatus) HousekeepingEquivalent() HousekeepingStatus {
	switch s {
	case CleaningClean:
		return HousekeepingClean
	case CleaningInspected:
		return HousekeepingInspected
	default:
		return HousekeepingDirty
	}
}

func CleaningTaskStatusOptions() []EnumOption {
	return []EnumOption{
		{Value: string(CleaningPending), Label: CleaningPending.Label()},
		{Value: string(CleaningInProgress), Label: CleaningInProgress.Label()},
		{Value: string(CleaningClean), Label: CleaningClean.Label()},
		{Value: string(CleaningInspected), Label: CleaningInspected.Label()},
	}
}

type CleaningTriggerSource string

const (
	TriggerDeparture  CleaningTriggerSource = "departure"
	TriggerNightAudit CleaningTriggerSource = "night_audit"
	TriggerManual     CleaningTriggerSource = "manual"
)

func (t CleaningTriggerSource) Label() string {
	switch t {
	case TriggerDeparture:
		return "Checkout"
	case TriggerNightAudit:
		return "Night audit"
	case TriggerManual:
		return "Manual"
	default:
		return string(t)
	}
}

type CleaningTask struct {
	ID               int64                 `json:"id"`
	PropertyID       int64                 `json:"property_id"`
	UnitID           int64                 `json:"unit_id"`
	StayID           *int64                `json:"stay_id"`
	ScheduledDate    date.Date             `json:"scheduled_date"`
	TriggerSource    CleaningTriggerSource `json:"trigger_source"`
	Status           CleaningTaskStatus    `json:"status" db:",default"`
	IsPriority       bool                  `json:"is_priority" db:",default"`
	AssignedTo       *int64                `json:"assigned_to"`
	StartedAt        *time.Time            `json:"started_at"`
	FinishedAt       *time.Time            `json:"finished_at"`
	InspectedAt      *time.Time            `json:"inspected_at"`
	InspectedBy      *int64                `json:"inspected_by"`
	Remark           *string               `json:"remark"`
	NeedsMaintenance bool                  `json:"needs_maintenance" db:",default"`
	IdempotencyKey   *string               `json:"idempotency_key"`
	CreatedAt        time.Time             `json:"created_at"`
	UpdatedAt        time.Time             `json:"updated_at"`

	Unit     *Unit `json:"unit,omitzero" model:"belongs_to"`
	Stay     *Stay `json:"stay,omitzero" model:"belongs_to"`
	Assignee *User `json:"assignee,omitzero" model:"belongs_to" fk:"assigned_to"`
}
