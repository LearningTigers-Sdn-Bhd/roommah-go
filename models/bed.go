package models

import "time"

type Bed struct {
	ID                 int64              `json:"id"`
	UnitID             int64              `json:"unit_id"`
	Label              string             `json:"label"`
	Position           int                `json:"position" db:",default"`
	HousekeepingStatus HousekeepingStatus `json:"housekeeping_status" db:",default"`
	StatusChangedBy    *int64             `json:"status_changed_by"`
	StatusChangedAt    *time.Time         `json:"status_changed_at"`
	ArchivedAt         *time.Time         `json:"archived_at"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`

	Unit *Unit `json:"unit,omitzero" model:"belongs_to"`
}

func (b Bed) IsArchived() bool {
	return b.ArchivedAt != nil
}
