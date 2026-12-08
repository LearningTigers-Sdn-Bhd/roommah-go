package inventory

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func lockRatePlanCatalogue(ctx context.Context, propertyID int64) error {
	_, err := db.SelectOne[int64](ctx, `select id from properties where id = ? for update`, propertyID)
	return err
}

func lockRatePlan(ctx context.Context, propertyID, id int64) (models.RatePlan, error) {
	return model.Query[models.RatePlan]().WhereEq("property_id", propertyID).WhereEq("id", id).LockForUpdate().First(ctx)
}

func RatePlanUnitTypeIDs(ctx context.Context, plan models.RatePlan) ([]int64, error) {
	return db.Select[int64](ctx, `select ut.id from unit_types ut where ut.property_id = ? and
		(ut.id = ? or exists(select from rate_plan_unit_types l where l.rate_plan_id = ? and l.unit_type_id = ut.id)) order by ut.id`,
		plan.PropertyID, plan.UnitTypeID, plan.ID)
}

func validateRateDerivation(ctx context.Context, plan models.RatePlan, parentID int64, adjustment RateAdjustment) error {
	if err := adjustment.validate(); err != nil {
		return err
	}
	if plan.IsPackage() && adjustment.Kind != models.DeriveRatePercent {
		return ErrRateDerivationInvalid
	}
	if parentID == plan.ID {
		return ErrRateParentInvalid
	}
	followers, err := activeRateFollowers(ctx, plan.PropertyID, plan.ID)
	if err != nil {
		return err
	}
	if len(followers) > 0 {
		return ErrRatePlanHasFollowers
	}
	parent, err := model.Query[models.RatePlan]().WhereEq("property_id", plan.PropertyID).WhereEq("id", parentID).First(ctx)
	if err != nil {
		return err
	}
	unitIDs, err := RatePlanUnitTypeIDs(ctx, plan)
	if err != nil {
		return err
	}
	return checkRateParentForPlan(ctx, parent, plan.PricingBasis, plan.FixedNights, plan.PackageUnit, unitIDs)
}

func checkRateParent(ctx context.Context, parent models.RatePlan, basis models.PricingBasis, unitIDs []int64) error {
	return checkRateParentForPlan(ctx, parent, basis, parent.FixedNights, parent.PackageUnit, unitIDs)
}

func checkRateParentForPlan(ctx context.Context, parent models.RatePlan, basis models.PricingBasis, fixedNights *int, pkgUnit *models.PackageUnit, unitIDs []int64) error {
	if parent.PricingBasis == models.PricingDayUse || parent.ParentRatePlanID != nil || parent.IsArchived() || parent.PricingBasis != basis || len(unitIDs) == 0 {
		return ErrRateParentInvalid
	}
	if basis == models.PricingPackage {
		if !equalIntPtr(parent.FixedNights, fixedNights) || !equalPackageUnitPtr(parent.PackageUnit, pkgUnit) {
			return ErrRateParentInvalid
		}
	}
	parentTypes, err := RatePlanUnitTypeIDs(ctx, parent)
	if err != nil {
		return err
	}
	for _, id := range unitIDs {
		if !slices.Contains(parentTypes, id) {
			return ErrRateParentInvalid
		}
	}
	return nil
}

func equalPackageUnitPtr(a, b *models.PackageUnit) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func activeRateFollowers(ctx context.Context, propertyID, parentID int64) ([]models.RatePlan, error) {
	return model.Query[models.RatePlan]().WhereEq("property_id", propertyID).WhereEq("parent_rate_plan_id", parentID).
		WhereEq("active", true).WhereNull("archived_at").Get(ctx)
}

func validateRatePlanLinks(ctx context.Context, plan models.RatePlan, basis models.PricingBasis, unitIDs []int64) error {
	if basis == "" {
		basis = plan.PricingBasis
	}
	if len(unitIDs) == 0 {
		var err error
		unitIDs, err = RatePlanUnitTypeIDs(ctx, plan)
		if err != nil {
			return err
		}
	}
	if plan.ParentRatePlanID != nil {
		parent, err := model.Query[models.RatePlan]().WhereEq("property_id", plan.PropertyID).WhereEq("id", *plan.ParentRatePlanID).First(ctx)
		if err != nil {
			return err
		}
		return checkRateParent(ctx, parent, basis, unitIDs)
	}
	followers, err := activeRateFollowers(ctx, plan.PropertyID, plan.ID)
	if err != nil {
		return err
	}
	for _, follower := range followers {
		needed, err := RatePlanUnitTypeIDs(ctx, follower)
		if err != nil {
			return err
		}
		for _, id := range needed {
			if basis != follower.PricingBasis || !slices.Contains(unitIDs, id) {
				return ErrRatePlanHasFollowers
			}
		}
	}
	return nil
}
