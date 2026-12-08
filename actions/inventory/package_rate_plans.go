package inventory

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrPackageRateSettings = errors.New("Enter valid package nights (0–30), charged unit, and optional extra-night plan.")
	ErrPackageNightsLocked = errors.New("Package nights cannot change while this plan follows or is followed by another package.")
)

type PackageRateSettings struct {
	FixedNights          *int                          `json:"fixed_nights"`
	PackageUnit          *models.PackageUnit           `json:"package_unit"`
	ExtraNightRatePlanID *int64                        `json:"extra_night_rate_plan_id"`
	DropOutPricing       *models.PackageDropOutPricing `json:"drop_out_pricing"`
}

func applyPackageRateSettings(ctx context.Context, plan *models.RatePlan, settings PackageRateSettings, isCreate bool) error {
	if !plan.IsPackage() {
		plan.FixedNights, plan.PackageUnit = nil, nil
		plan.ExtraNightRatePlanID, plan.DropOutPricing = nil, nil
		return nil
	}
	if err := resolvePackageUnitAndNights(ctx, plan, settings, isCreate); err != nil {
		return err
	}
	if settings.DropOutPricing != nil && *settings.DropOutPricing != "" {
		if !settings.DropOutPricing.IsValid() {
			return ErrPackageRateSettings
		}
		plan.DropOutPricing = settings.DropOutPricing
	} else {
		plan.DropOutPricing = nil
	}
	if err := validateExtraNightPlan(ctx, plan, settings.ExtraNightRatePlanID); err != nil {
		return err
	}
	if plan.IsDayPackage() {
		plan.BookableOnline = false
		plan.ExtraNightRatePlanID = nil
	}
	return nil
}

func resolvePackageUnitAndNights(ctx context.Context, plan *models.RatePlan, settings PackageRateSettings, isCreate bool) error {
	if settings.FixedNights == nil {
		if plan.FixedNights == nil {
			return ErrPackageRateSettings
		}
	} else {
		if *settings.FixedNights < 0 || *settings.FixedNights > 30 {
			return ErrPackageRateSettings
		}
		if !isCreate && plan.FixedNights != nil && *plan.FixedNights != *settings.FixedNights {
			locked, err := PackageNightsLockedReason(ctx, plan.PropertyID, *plan)
			if err != nil {
				return err
			}
			if locked != "" {
				return ErrPackageNightsLocked
			}
		}
		plan.FixedNights = new(*settings.FixedNights)
	}
	if isCreate {
		if settings.PackageUnit == nil || !settings.PackageUnit.IsValid() {
			return ErrPackageRateSettings
		}
		plan.PackageUnit = new(*settings.PackageUnit)
	} else if settings.PackageUnit != nil && *settings.PackageUnit != "" {
		if !settings.PackageUnit.IsValid() {
			return ErrPackageRateSettings
		}
		if plan.PackageUnit != nil && *plan.PackageUnit != *settings.PackageUnit {
			locked, err := PackageNightsLockedReason(ctx, plan.PropertyID, *plan)
			if err != nil {
				return err
			}
			if locked != "" {
				return ErrPackageNightsLocked
			}
		}
		plan.PackageUnit = new(*settings.PackageUnit)
	}
	return nil
}

func validateExtraNightPlan(ctx context.Context, plan *models.RatePlan, extraID *int64) error {
	if extraID == nil {
		plan.ExtraNightRatePlanID = nil
		return nil
	}
	if plan.IsDayPackage() || *extraID == plan.ID {
		return ErrPackageRateSettings
	}
	extra, err := model.Query[models.RatePlan]().
		WhereEq("property_id", plan.PropertyID).
		WhereEq("id", *extraID).
		WhereEq("active", true).
		WhereNull("archived_at").
		First(ctx)
	if db.IsNotFound(err) {
		return ErrPackageRateSettings
	}
	if err != nil {
		return err
	}
	if extra.PricingBasis != models.PricingPerUnit && extra.PricingBasis != models.PricingPerGuest && extra.PricingBasis != models.PricingPerBed {
		return ErrPackageRateSettings
	}
	plan.ExtraNightRatePlanID = new(extra.ID)
	return nil
}

func PackageNightsLockedReason(ctx context.Context, propertyID int64, plan models.RatePlan) (string, error) {
	if !plan.IsPackage() {
		return "", nil
	}
	if plan.ParentRatePlanID != nil {
		parent, err := model.Query[models.RatePlan]().WhereEq("property_id", propertyID).WhereEq("id", *plan.ParentRatePlanID).First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return "", err
		}
		if err == nil {
			return fmt.Sprintf("The nights follow %s.", parent.Name), nil
		}
	}
	followers, err := activeRateFollowers(ctx, propertyID, plan.ID)
	if err != nil {
		return "", err
	}
	if len(followers) > 0 {
		return fmt.Sprintf("%s follows this plan, so its nights cannot change.", followers[0].Name), nil
	}
	return "", nil
}
