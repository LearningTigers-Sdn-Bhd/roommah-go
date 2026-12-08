package models

import (
	"time"

	"go.laravel.com/date"
)

type UnitBlockReason string

const (
	BlockMaintenance UnitBlockReason = "maintenance"
	BlockOwnerUse    UnitBlockReason = "owner_use"
	BlockOutOfOrder  UnitBlockReason = "out_of_order"
	BlockOther       UnitBlockReason = "other"
)

func (r UnitBlockReason) Label() string {
	switch r {
	case BlockMaintenance:
		return "Maintenance"
	case BlockOwnerUse:
		return "Owner use"
	case BlockOutOfOrder:
		return "Out of order"
	case BlockOther:
		return "Other"
	default:
		return string(r)
	}
}

func IsValidUnitBlockReason(r UnitBlockReason) bool {
	switch r {
	case BlockMaintenance, BlockOwnerUse, BlockOutOfOrder, BlockOther:
		return true
	default:
		return false
	}
}

func UnitBlockReasonOptions() []EnumOption {
	return []EnumOption{
		{Value: string(BlockMaintenance), Label: BlockMaintenance.Label()},
		{Value: string(BlockOwnerUse), Label: BlockOwnerUse.Label()},
		{Value: string(BlockOutOfOrder), Label: BlockOutOfOrder.Label()},
		{Value: string(BlockOther), Label: BlockOther.Label()},
	}
}

type UnitBlock struct {
	ID          int64           `json:"id"`
	PropertyID  int64           `json:"property_id"`
	UnitID      int64           `json:"unit_id"`
	BedID       *int64          `json:"bed_id"`
	Reason      UnitBlockReason `json:"reason"`
	StartsOn    date.Date       `json:"starts_on"`
	EndsOn      date.Date       `json:"ends_on"`
	Notes       *string         `json:"notes"`
	CreatedBy   *int64          `json:"created_by"`
	CompletedAt *time.Time      `json:"completed_at"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Unit *Unit `json:"unit,omitzero" model:"belongs_to"`
	Bed  *Bed  `json:"bed,omitzero" model:"belongs_to"`
}

func (b UnitBlock) IsOpen() bool {
	return b.CompletedAt == nil
}
