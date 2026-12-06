package models

import (
	"time"

	"go.laravel.com/db"
)

type ActivityLog struct {
	ID               int64                    `json:"id"`
	PropertyID       *int64                   `json:"property_id"`
	CauserID         *int64                   `json:"causer_id"`
	SupportSessionID *int64                   `json:"support_session_id"`
	Event            string                   `json:"event"`
	SubjectType      string                   `json:"subject_type"`
	SubjectID        int64                    `json:"subject_id"`
	Properties       *db.JSON[map[string]any] `json:"properties"`
	CreatedAt        time.Time                `json:"created_at"`
}
