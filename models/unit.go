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

type HousekeepingStatus string

const (
	HousekeepingClean     HousekeepingStatus = "clean"
	HousekeepingDirty     HousekeepingStatus = "dirty"
	HousekeepingInspected HousekeepingStatus = "inspected"
)

func (s HousekeepingStatus) Label() string {
	switch s {
	case HousekeepingClean:
		return "Clean"
	case HousekeepingDirty:
		return "Dirty"
	case HousekeepingInspected:
		return "Inspected"
	default:
		return string(s)
	}
}

func HousekeepingStatusOptions() []EnumOption {
	return []EnumOption{
		{Value: string(HousekeepingClean), Label: HousekeepingClean.Label()},
		{Value: string(HousekeepingDirty), Label: HousekeepingDirty.Label()},
		{Value: string(HousekeepingInspected), Label: HousekeepingInspected.Label()},
	}
}

type Unit struct {
	ID                 int64              `json:"id"`
	PropertyID         int64              `json:"property_id"`
	UnitTypeID         int64              `json:"unit_type_id"`
	UnitGroupID        *int64             `json:"unit_group_id"`
	Name               string             `json:"name"`
	Status             UnitStatus         `json:"status" db:",default"`
	HousekeepingStatus HousekeepingStatus `json:"housekeeping_status" db:",default"`
	Position           int                `json:"position" db:",default"`
	ArchivedAt         *time.Time         `json:"archived_at"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`

	Property  *Property  `json:"property,omitzero" model:"belongs_to"`
	UnitType  *UnitType  `json:"unit_type,omitzero" model:"belongs_to"`
	UnitGroup *UnitGroup `json:"unit_group,omitzero" model:"belongs_to"`
}

func (u Unit) IsArchived() bool {
	return u.ArchivedAt != nil || u.Status == UnitArchived
}
