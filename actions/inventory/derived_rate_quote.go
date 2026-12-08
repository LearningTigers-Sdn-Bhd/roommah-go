package inventory

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

var ErrRateParentInvalid = errors.New("choose an active base plan for the same pricing basis and unit types")

func ratePlanPriceSource(ctx context.Context, plan models.RatePlan, unitTypeID int64) (models.RatePlan, error) {
	if plan.ParentRatePlanID == nil || plan.IsComplimentary {
		return plan, nil
	}
	parent, err := model.Query[models.RatePlan]().WhereEq("property_id", plan.PropertyID).WhereEq("id", *plan.ParentRatePlanID).First(ctx)
	if db.IsNotFound(err) {
		return parent, ErrRateParentInvalid
	}
	if err != nil {
		return parent, err
	}
	if parent.IsArchived() {
		return parent, ErrRatePlanArchived
	}
	if parent.ID == plan.ID || parent.ParentRatePlanID != nil || parent.PricingBasis != plan.PricingBasis {
		return parent, ErrRateParentInvalid
	}
	if plan.IsPackage() && (!equalIntPtr(parent.FixedNights, plan.FixedNights) || !equalPackageUnitPtr(parent.PackageUnit, plan.PackageUnit)) {
		return parent, ErrRateParentInvalid
	}
	linked, err := IsPlanLinkedToUnitType(ctx, parent.ID, unitTypeID)
	if err == nil && !linked {
		return parent, ErrRateUnitTypeNotLinked
	}
	return parent, err
}

func applyRateDerivation(night QuotedNight, plan models.RatePlan, adults, children, beds int) QuotedNight {
	if plan.IsComplimentary || plan.Derivation == nil || plan.DerivationValue == nil {
		return night
	}
	value := *plan.DerivationValue
	switch *plan.Derivation {
	case models.DeriveRatePercent:
		factor := numeric.FromInt(1).Add(value.Div(numeric.FromInt(100), 8))
		night.BaseAmount = nonnegativeRate(night.BaseAmount.Mul(factor).Round(2))
		night.ExtraAmount = nonnegativeRate(night.ExtraAmount.Mul(factor).Round(2))
		night.SupplementAmount = nonnegativeRate(night.SupplementAmount.Mul(factor).Round(2))
	case models.DeriveRateAmount:
		units := 1
		switch plan.PricingBasis {
		case models.PricingPerGuest:
			units = adults + max(0, children)
		case models.PricingPerBed:
			units = max(1, beds)
		}
		night = adjustNightByAmount(night, value.Mul(numeric.FromInt(int64(units))).Round(2))
	}
	night.Amount = night.BaseAmount.Add(night.ExtraAmount).Add(night.SupplementAmount).Round(2)
	return night
}

func adjustNightByAmount(night QuotedNight, change numeric.Decimal) QuotedNight {
	base := night.BaseAmount.Add(change)
	night.BaseAmount = nonnegativeRate(base)
	if base.Sign() < 0 {
		extra := night.ExtraAmount.Add(base)
		night.ExtraAmount = nonnegativeRate(extra)
		if extra.Sign() < 0 {
			night.SupplementAmount = nonnegativeRate(night.SupplementAmount.Add(extra))
		}
	}
	return night
}

func nonnegativeRate(amount numeric.Decimal) numeric.Decimal {
	if amount.Sign() < 0 {
		return numeric.FromInt(0)
	}
	return amount
}

func QuoteDailyRateAmounts(ctx context.Context, plan models.RatePlan, unitType models.UnitType, from, to date.Date, occupancies []int) (map[date.Date]map[int]numeric.Decimal, error) {
	source, err := ratePlanPriceSource(ctx, plan, unitType.ID)
	if err != nil {
		return nil, err
	}
	rows, occupancyPrices, hasDaily, err := loadStayDailyRates(ctx, source.ID, unitType.ID, from, to.AddDays(1))
	if err != nil {
		return nil, err
	}
	prices := make(map[date.Date]map[int]numeric.Decimal)
	for day := from; !day.After(to); day = day.AddDays(1) {
		for _, adults := range occupancies {
			night, err := priceSingleNight(source, unitType, day, rateQuoteParty{adults: adults}, rows[day], occupancyPrices, hasDaily)
			if errors.Is(err, ErrRateMissing) {
				continue
			}
			if err != nil {
				return nil, err
			}
			if prices[day] == nil {
				prices[day] = make(map[int]numeric.Decimal, len(occupancies))
			}
			prices[day][adults] = applyRateDerivation(night, plan, adults, 0, 1).Amount
		}
	}
	return prices, nil
}

func calendarPriceOccupancy(plan models.RatePlan, unitType models.UnitType) int {
	if plan.PricingBasis == models.PricingPerGuest || plan.PricingBasis == models.PricingPerBed {
		return 1
	}
	return max(1, unitType.BaseOccupancy)
}
