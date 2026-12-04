package models

import (
	"time"

	"go.laravel.com/date"
)

type BusinessDateStatus string

const (
	BusinessDateOpen     BusinessDateStatus = "open"
	BusinessDateAuditing BusinessDateStatus = "auditing"
	BusinessDateClosed   BusinessDateStatus = "closed"
)

type BusinessDate struct {
	ID         int64              `json:"id"`
	PropertyID int64              `json:"property_id"`
	Date       date.Date          `json:"date"`
	Status     BusinessDateStatus `json:"status"`
	OpenedAt   time.Time          `json:"opened_at"`
	ClosedAt   *time.Time         `json:"closed_at"`
	ClosedBy   *int64             `json:"closed_by"`
	CreatedAt  time.Time          `json:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at"`
}
