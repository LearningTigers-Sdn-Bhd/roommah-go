package models

import (
	"go.laravel.com/date"
	"time"
)

type GuestRequest struct {
	ID                   int64              `json:"id"`
	PropertyID           int64              `json:"-"`
	StayID               *int64             `json:"stayId"`
	UnitID               *int64             `json:"unitId"`
	Type                 GuestRequestType   `json:"type"`
	Source               GuestRequestSource `json:"source"`
	Details              string             `json:"details"`
	Status               GuestRequestStatus `json:"status"`
	AssignedTo           *int64             `json:"assignedTo"`
	OpenedBy             *int64             `json:"openedBy"`
	OpenedAt             time.Time          `json:"openedAt"`
	OpenedBusinessDate   date.Date          `json:"openedBusinessDate"`
	ResolvedBy           *int64             `json:"resolvedBy"`
	ResolvedAt           *time.Time         `json:"resolvedAt"`
	ResolvedBusinessDate *date.Date         `json:"resolvedBusinessDate"`
	ResolutionNote       *string            `json:"resolutionNote"`
	CreatedAt            time.Time          `json:"-"`
	UpdatedAt            time.Time          `json:"-"`
}
