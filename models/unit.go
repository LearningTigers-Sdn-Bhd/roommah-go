package models

import "time"

type UnitStatus string

const (
	UnitAvailable   UnitStatus = "available"
	UnitMaintenance UnitStatus = "maintenance"
	UnitArchived    UnitStatus = "archived"
)

func (s UnitStatus) Label() string {
	switch s {
	case UnitAvailable:
		return "Available"
	case UnitMaintenance:
		return "Maintenance"
	case UnitArchived:
		return "Archived"
	default:
		return string(s)
	}
}

type Unit struct {
	ID         int64      `json:"id"`
	PropertyID int64      `json:"property_id"`
	UnitTypeID int64      `json:"unit_type_id"`
	Name       string     `json:"name"`
	Status     UnitStatus `json:"status" db:",default"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Property *Property `json:"property,omitzero" model:"belongs_to"`
	UnitType *UnitType `json:"unit_type,omitzero" model:"belongs_to"`
}
