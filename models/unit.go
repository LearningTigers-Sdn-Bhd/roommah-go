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

func (s HousekeepingStatus) Valid() bool {
	return s == HousekeepingClean || s == HousekeepingDirty || s == HousekeepingInspected
}

func (s HousekeepingStatus) CanTransitionTo(next HousekeepingStatus) bool {
	switch s {
	case HousekeepingDirty:
		return next == HousekeepingClean
	case HousekeepingClean:
		return next == HousekeepingDirty || next == HousekeepingInspected
	case HousekeepingInspected:
		return next == HousekeepingDirty
	default:
		return false
	}
}

func (s HousekeepingStatus) MovesFor(canInspect bool) []EnumOption {
	candidates := []HousekeepingStatus{HousekeepingDirty, HousekeepingClean, HousekeepingInspected}
	out := make([]EnumOption, 0, 2)
	for _, next := range candidates {
		if !s.CanTransitionTo(next) {
			continue
		}
		if next == HousekeepingInspected && !canInspect {
			continue
		}
		out = append(out, EnumOption{Value: string(next), Label: next.Label()})
	}
	return out
}

func (s HousekeepingStatus) Badge() Badge {
	tone := ToneSuccess
	switch s {
	case HousekeepingDirty:
		tone = ToneWarning
	case HousekeepingInspected:
		tone = ToneInfo
	}
	return Badge{Value: string(s), Label: s.Label(), Tone: tone}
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
	Beds      []Bed      `json:"beds,omitzero" model:"has_many"`
}

func (u Unit) IsArchived() bool {
	return u.ArchivedAt != nil || u.Status == UnitArchived
}
