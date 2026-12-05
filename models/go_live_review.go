package models

import (
	"time"

	"go.laravel.com/date"
)

type GoLiveDecision string

const (
	GoLiveApproved  GoLiveDecision = "approved"
	GoLiveRejected  GoLiveDecision = "rejected"
	GoLiveWithdrawn GoLiveDecision = "withdrawn"
)

type GoLiveReview struct {
	ID          int64           `json:"id"`
	PropertyID  int64           `json:"property_id"`
	SubmittedBy int64           `json:"submitted_by"`
	SubmittedAt time.Time       `json:"submitted_at"`
	Decision    *GoLiveDecision `json:"decision"`
	Reason      *string         `json:"reason"`
	DecidedBy   *int64          `json:"decided_by"`
	DecidedAt   *time.Time      `json:"decided_at"`
	OpeningDate *date.Date      `json:"opening_date"`
}
