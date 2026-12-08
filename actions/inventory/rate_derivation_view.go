package inventory

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type RateDerivationView struct {
	Plan               models.RatePlan   `json:"plan"`
	Parents            []models.RatePlan `json:"parents"`
	CanCopyDiscounts   bool              `json:"canCopyDiscounts"`
	CannotFollowReason string            `json:"cannotFollowReason,omitempty"`
}

type DerivedPricePreview struct {
	UnitType string           `json:"unitType"`
	Parent   *numeric.Decimal `json:"parent"`
	Derived  *numeric.Decimal `json:"derived"`
}

func RateDerivationOptions(ctx context.Context, propertyID, id int64) (RateDerivationView, error) {
	plan, err := model.Query[models.RatePlan]().WhereEq("property_id", propertyID).WhereEq("id", id).First(ctx)
	if err != nil {
		return RateDerivationView{}, err
	}
	view := RateDerivationView{Plan: plan, Parents: []models.RatePlan{}}
	followers, err := activeRateFollowers(ctx, propertyID, id)
	if err != nil || plan.IsArchived() || len(followers) != 0 {
		return view, err
	}
	unitIDs, err := RatePlanUnitTypeIDs(ctx, plan)
	if err != nil {
		return view, err
	}
	plans, err := model.Query[models.RatePlan]().WhereEq("property_id", propertyID).WhereEq("active", true).
		WhereNull("archived_at").WhereNull("parent_rate_plan_id").WhereEq("pricing_basis", plan.PricingBasis).
		Where("id", "<>", id).OrderBy("name").OrderBy("id").Get(ctx)
	if err != nil {
		return view, err
	}
	for _, parent := range plans {
		if err := checkRateParentForPlan(ctx, parent, plan.PricingBasis, plan.FixedNights, plan.PackageUnit, unitIDs); errors.Is(err, ErrRateParentInvalid) {
			continue
		} else if err != nil {
			return view, err
		}
		view.Parents = append(view.Parents, parent)
	}
	if len(view.Parents) == 0 && plan.IsPackage() && len(unitIDs) > 0 {
		types, err := model.Query[models.UnitType]().WhereEq("property_id", propertyID).WhereIn("id", unitIDs).OrderBy("name").Get(ctx)
		if err != nil {
			return view, err
		}
		names := make([]string, len(types))
		for i, t := range types {
			names[i] = t.Name
		}
		view.CannotFollowReason = fmt.Sprintf("No other package with the same nights and charged unit sells %s.", strings.Join(names, ", "))
	}
	if plan.ParentRatePlanID != nil {
		view.CanCopyDiscounts, err = parentDiscountsAvailable(ctx, plan.ID, *plan.ParentRatePlanID)
	}
	return view, err
}

func PreviewRateDerivation(ctx context.Context, propertyID, planID, parentID int64, adjustment RateAdjustment, day date.Date) ([]DerivedPricePreview, error) {
	plan, err := model.Query[models.RatePlan]().WhereEq("property_id", propertyID).WhereEq("id", planID).First(ctx)
	if err != nil {
		return nil, err
	}
	if err := validateRateDerivation(ctx, plan, parentID, adjustment); err != nil {
		return nil, err
	}
	unitIDs, err := RatePlanUnitTypeIDs(ctx, plan)
	if err != nil {
		return nil, err
	}
	unitTypes, err := model.Query[models.UnitType]().WhereEq("property_id", propertyID).WhereIn("id", unitIDs).OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	plan.ParentRatePlanID, plan.Derivation, plan.DerivationValue = &parentID, &adjustment.Kind, adjustment.Value
	previews := make([]DerivedPricePreview, 0, len(unitTypes))
	for _, u := range unitTypes {
		preview, err := previewDerivedUnit(ctx, plan, u, day)
		if err != nil {
			return nil, err
		}
		previews = append(previews, preview)
	}
	return previews, nil
}

func previewDerivedUnit(ctx context.Context, plan models.RatePlan, unitType models.UnitType, day date.Date) (DerivedPricePreview, error) {
	result := DerivedPricePreview{UnitType: unitType.Name}
	parent, err := ratePlanPriceSource(ctx, plan, unitType.ID)
	if err != nil {
		return result, err
	}
	if plan.IsPackage() {
		parentAmt, err := PackageCalendarAmount(ctx, parent, unitType.ID, day)
		if err != nil {
			return result, err
		}
		derivedAmt, err := PackageCalendarAmount(ctx, plan, unitType.ID, day)
		if err != nil {
			return result, err
		}
		result.Parent, result.Derived = parentAmt, derivedAmt
		return result, nil
	}
	adults := calendarPriceOccupancy(plan, unitType)
	base, err := QuoteDailyRateAmounts(ctx, parent, unitType, day, day, []int{adults})
	if err != nil {
		return result, err
	}
	derived, err := QuoteDailyRateAmounts(ctx, plan, unitType, day, day, []int{adults})
	if err != nil {
		return result, err
	}
	if prices := base[day]; prices != nil {
		result.Parent = new(prices[adults])
	}
	if prices := derived[day]; prices != nil {
		result.Derived = new(prices[adults])
	}
	return result, nil
}

func parentDiscountsAvailable(ctx context.Context, planID, parentID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `select not exists(select from rate_plan_stay_discounts where rate_plan_id = ?)
		and exists(select from rate_plan_stay_discounts where rate_plan_id = ?)`, planID, parentID)
}
