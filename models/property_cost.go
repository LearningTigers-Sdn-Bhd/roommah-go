package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type PropertyCostCategory string

const (
	CostCatUtilities   PropertyCostCategory = "utilities"
	CostCatMaintenance PropertyCostCategory = "maintenance"
	CostCatCleaning    PropertyCostCategory = "cleaning"
	CostCatSupplies    PropertyCostCategory = "supplies"
	CostCatInsurance   PropertyCostCategory = "insurance"
	CostCatManagement  PropertyCostCategory = "management"
	CostCatOther       PropertyCostCategory = "other"
)

func (c PropertyCostCategory) Label() string {
	switch c {
	case CostCatUtilities:
		return "Utilities"
	case CostCatMaintenance:
		return "Maintenance"
	case CostCatCleaning:
		return "Cleaning"
	case CostCatSupplies:
		return "Supplies"
	case CostCatInsurance:
		return "Insurance"
	case CostCatManagement:
		return "Management"
	case CostCatOther:
		return "Other"
	default:
		return string(c)
	}
}

func IsValidPropertyCostCategory(c PropertyCostCategory) bool {
	switch c {
	case CostCatUtilities, CostCatMaintenance, CostCatCleaning, CostCatSupplies, CostCatInsurance, CostCatManagement, CostCatOther:
		return true
	default:
		return false
	}
}

func PropertyCostCategoryOptions() []EnumOption {
	return []EnumOption{
		{Value: string(CostCatUtilities), Label: CostCatUtilities.Label()},
		{Value: string(CostCatMaintenance), Label: CostCatMaintenance.Label()},
		{Value: string(CostCatCleaning), Label: CostCatCleaning.Label()},
		{Value: string(CostCatSupplies), Label: CostCatSupplies.Label()},
		{Value: string(CostCatInsurance), Label: CostCatInsurance.Label()},
		{Value: string(CostCatManagement), Label: CostCatManagement.Label()},
		{Value: string(CostCatOther), Label: CostCatOther.Label()},
	}
}

type CostRecurrence string

const (
	CostOnce    CostRecurrence = "once"
	CostMonthly CostRecurrence = "monthly"
)

func (r CostRecurrence) Label() string {
	switch r {
	case CostOnce:
		return "Once"
	case CostMonthly:
		return "Monthly"
	default:
		return string(r)
	}
}

func IsValidCostRecurrence(r CostRecurrence) bool {
	return r == CostOnce || r == CostMonthly
}

func CostRecurrenceOptions() []EnumOption {
	return []EnumOption{
		{Value: string(CostOnce), Label: CostOnce.Label()},
		{Value: string(CostMonthly), Label: CostMonthly.Label()},
	}
}

type CostScope string

const (
	CostScopeAllUnits    CostScope = "all_units"
	CostScopeChosenUnits CostScope = "chosen_units"
)

func (s CostScope) Label() string {
	switch s {
	case CostScopeAllUnits:
		return "All units"
	case CostScopeChosenUnits:
		return "Chosen units"
	default:
		return string(s)
	}
}

func IsValidCostScope(s CostScope) bool {
	return s == CostScopeAllUnits || s == CostScopeChosenUnits
}

func CostScopeOptions() []EnumOption {
	return []EnumOption{
		{Value: string(CostScopeAllUnits), Label: CostScopeAllUnits.Label()},
		{Value: string(CostScopeChosenUnits), Label: CostScopeChosenUnits.Label()},
	}
}

type CostAllocation string

const (
	CostAllocEqually  CostAllocation = "equally"
	CostAllocByNights CostAllocation = "by_nights"
)

func (a CostAllocation) Label() string {
	switch a {
	case CostAllocEqually:
		return "Equally"
	case CostAllocByNights:
		return "By nights booked"
	default:
		return string(a)
	}
}

func IsValidCostAllocation(a CostAllocation) bool {
	return a == CostAllocEqually || a == CostAllocByNights
}

func CostAllocationOptions() []EnumOption {
	return []EnumOption{
		{Value: string(CostAllocEqually), Label: CostAllocEqually.Label()},
		{Value: string(CostAllocByNights), Label: CostAllocByNights.Label()},
	}
}

type PropertyCost struct {
	StayID     *int64               `json:"stay_id"`
	ID         int64                `json:"id"`
	PropertyID int64                `json:"property_id"`
	Name       string               `json:"name"`
	Category   PropertyCostCategory `json:"category"`
	Amount     numeric.Decimal      `json:"amount"`
	Recurrence CostRecurrence       `json:"recurrence"`
	StartsOn   date.Date            `json:"starts_on"`
	EndsOn     *date.Date           `json:"ends_on"`
	Scope      CostScope            `json:"scope"`
	Allocation CostAllocation       `json:"allocation"`
	Notes      *string              `json:"notes"`
	CreatedBy  *int64               `json:"created_by"`
	ArchivedAt *time.Time           `json:"archived_at"`
	CreatedAt  time.Time            `json:"created_at"`
	UpdatedAt  time.Time            `json:"updated_at"`
}

func (c PropertyCost) IsArchived() bool {
	return c.ArchivedAt != nil
}

type PropertyCostUnit struct {
	PropertyCostID int64 `json:"property_cost_id"`
	UnitID         int64 `json:"unit_id"`
	PropertyID     int64 `json:"property_id"`
}
