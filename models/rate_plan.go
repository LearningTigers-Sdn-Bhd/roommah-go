package models

import (
	"time"

	"go.laravel.com/numeric"
)

type PricingBasis string

const (
	PricingPerUnit  PricingBasis = "per_unit"
	PricingPerGuest PricingBasis = "per_guest"
	PricingDayUse   PricingBasis = "day_use"
	PricingPerBed   PricingBasis = "per_bed"
	PricingPackage  PricingBasis = "package"
)

func (b PricingBasis) Label() string {
	switch b {
	case PricingDayUse:
		return "Day use"
	case PricingPackage:
		return "Package"
	case PricingPerUnit:
		return "Per unit"
	case PricingPerGuest:
		return "Per guest"
	case PricingPerBed:
		return "Per bed"
	default:
		return string(b)
	}
}

func IsValidPricingBasis(b PricingBasis) bool {
	return b == PricingPerUnit || b == PricingPerGuest || b == PricingDayUse || b == PricingPerBed || b == PricingPackage
}

type StayDiscountType string

const (
	StayDiscountPercent StayDiscountType = "percent"
	StayDiscountAmount  StayDiscountType = "amount"
)

func IsValidStayDiscountType(t StayDiscountType) bool {
	return t == StayDiscountPercent || t == StayDiscountAmount
}

type RatePlan struct {
	DayUseMinHours        *int                   `json:"day_use_min_hours"`
	DayUseMaxHours        *int                   `json:"day_use_max_hours"`
	DayUseFrom            *int                   `json:"day_use_from"`
	DayUseUntil           *int                   `json:"day_use_until"`
	FixedNights           *int                   `json:"fixed_nights"`
	PackageUnit           *PackageUnit           `json:"package_unit"`
	ExtraNightRatePlanID  *int64                 `json:"extra_night_rate_plan_id"`
	DropOutPricing        *PackageDropOutPricing `json:"drop_out_pricing"`
	NeedsChildPriceReview bool                   `json:"needs_child_price_review" db:",default"`
	ParentRatePlanID      *int64                 `json:"parent_rate_plan_id"`
	Derivation            *RateDerivation        `json:"derivation"`
	DerivationValue       *numeric.Decimal       `json:"derivation_value"`
	ID                    int64                  `json:"id"`
	PropertyID            int64                  `json:"property_id"`
	UnitTypeID            int64                  `json:"unit_type_id"`
	Name                  string                 `json:"name"`
	Description           *string                `json:"description"`
	PricingBasis          PricingBasis           `json:"pricing_basis" db:",default"`
	NightlyRate           numeric.Decimal        `json:"nightly_rate"`
	ExtraAdultAmount      numeric.Decimal        `json:"extra_adult_amount" db:",default"`
	ExtraChildAmount      numeric.Decimal        `json:"extra_child_amount" db:",default"`
	SingleSupplement      numeric.Decimal        `json:"single_supplement" db:",default"`
	IsComplimentary       bool                   `json:"is_complimentary" db:",default"`
	Position              int                    `json:"position" db:",default"`
	BookableOnline        bool                   `json:"bookable_online" db:",default"`
	Active                bool                   `json:"active" db:",default"`
	ArchivedAt            *time.Time             `json:"archived_at"`
	CreatedAt             time.Time              `json:"created_at"`
	UpdatedAt             time.Time              `json:"updated_at"`

	CompanyAccess   RatePlanCompanyAccess `json:"company_access" db:",default"`
	CompanyMarket   *CompanyMarket        `json:"company_market"`
	CompanyAtDesk   bool                  `json:"company_at_desk" db:",default"`
	CompanyInPortal bool                  `json:"company_in_portal" db:",default"`

	Property *Property `json:"property,omitzero" model:"belongs_to"`
	UnitType *UnitType `json:"unit_type,omitzero" model:"belongs_to"`
}

func (p RatePlan) IsArchived() bool {
	return p.ArchivedAt != nil || !p.Active
}

func (p RatePlan) IsPackage() bool {
	return p.PricingBasis == PricingPackage
}

func (p RatePlan) IsDayPackage() bool {
	return p.PricingBasis == PricingPackage && p.FixedNights != nil && *p.FixedNights == 0
}

func (p RatePlan) UsesChildPrices() bool {
	if p.PricingBasis == PricingPerGuest {
		return true
	}
	return p.PricingBasis == PricingPackage && p.PackageUnit != nil && *p.PackageUnit == PackageUnitPerGuest
}

type RatePlanStayDiscount struct {
	ID           int64            `json:"id"`
	RatePlanID   int64            `json:"rate_plan_id"`
	MinNights    int              `json:"min_nights"`
	DiscountType StayDiscountType `json:"discount_type"`
	Value        numeric.Decimal  `json:"value"`
	FromNight    int              `json:"from_night" db:",default"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
}
