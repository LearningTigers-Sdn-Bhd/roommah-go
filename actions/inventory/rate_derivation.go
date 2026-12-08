package inventory

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrRateDerivationInvalid     = errors.New("enter a valid adjustment with a decrease below 100%")
	ErrConfirmRateConversion     = errors.New("confirm that this plan's current prices will be cleared")
	ErrRatePlanHasFollowers      = errors.New("an active derived plan still follows this rate plan")
	ErrDerivedRateHasNoOwnPrices = errors.New("this plan follows another plan. Edit its restrictions here or change the parent prices")
	ErrDerivedRateNameTaken      = errors.New("an active rate plan already uses that name")
)

type RateAdjustment struct {
	Kind  models.RateDerivation `json:"derivation"`
	Value *numeric.Decimal      `json:"derivation_value"`
}

func (a RateAdjustment) validate() error {
	if a.Value == nil || !a.Value.Equal(a.Value.Round(2)) || a.Value.Cmp(numeric.MustParse("9999999999.99")) > 0 ||
		a.Value.Cmp(numeric.MustParse("-9999999999.99")) < 0 {
		return ErrRateDerivationInvalid
	}
	if a.Kind != models.DeriveRateAmount && (a.Kind != models.DeriveRatePercent || a.Value.Cmp(numeric.FromInt(-100)) <= 0) {
		return ErrRateDerivationInvalid
	}
	return nil
}

func SetRateDerivation(ctx context.Context, prop *models.Property, actor *models.User, planID int64, parentID *int64, adjustment RateAdjustment, confirm bool) error {
	changed, err := db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		if err := lockRatePlanCatalogue(ctx, prop.ID); err != nil {
			return false, err
		}
		plan, err := lockRatePlan(ctx, prop.ID, planID)
		if err != nil {
			return false, err
		}
		if plan.IsArchived() {
			return false, ErrRatePlanArchived
		}
		if parentID == nil {
			return stopFollowing(ctx, prop, actor, &plan)
		}
		if err := validateRateDerivation(ctx, plan, *parentID, adjustment); err != nil {
			return false, err
		}
		if plan.ParentRatePlanID == nil && !confirm {
			return false, ErrConfirmRateConversion
		}
		return saveRateDerivation(ctx, prop, actor, &plan, *parentID, adjustment)
	})
	if err == nil && changed {
		notifyRatePlanPrices(ctx, prop.ID, planID)
	}
	return err
}

func CreateDerivedRatePlan(ctx context.Context, prop *models.Property, actor *models.User, parentID int64, name string, unitTypeIDs []int64, adjustment RateAdjustment) (models.RatePlan, error) {
	if err := adjustment.validate(); err != nil {
		return models.RatePlan{}, err
	}
	plan, err := db.TransactionValue(ctx, func(ctx context.Context) (models.RatePlan, error) {
		if err := lockRatePlanCatalogue(ctx, prop.ID); err != nil {
			return models.RatePlan{}, err
		}
		parent, err := lockRatePlan(ctx, prop.ID, parentID)
		if err != nil {
			return models.RatePlan{}, err
		}
		if err := checkRateParentForPlan(ctx, parent, parent.PricingBasis, parent.FixedNights, parent.PackageUnit, unitTypeIDs); err != nil {
			return models.RatePlan{}, err
		}
		if parent.IsPackage() && adjustment.Kind != models.DeriveRatePercent {
			return models.RatePlan{}, ErrRateDerivationInvalid
		}
		name = strings.TrimSpace(name)
		taken, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).WhereEq("active", true).
			WhereNull("archived_at").WhereRaw("lower(name) = lower(?)", name).Exists(ctx)
		if err != nil || taken {
			if err == nil {
				err = ErrDerivedRateNameTaken
			}
			return models.RatePlan{}, err
		}
		plan, err := CreateRatePlan(ctx, prop, actor, RatePlanInput{
			Name: name, PricingBasis: parent.PricingBasis, UnitTypeIDs: unitTypeIDs,
			Package: PackageRateSettings{FixedNights: parent.FixedNights, PackageUnit: parent.PackageUnit},
		})
		if err != nil {
			return models.RatePlan{}, err
		}
		_, err = saveRateDerivation(ctx, prop, actor, &plan, parent.ID, adjustment)
		return plan, err
	})
	if err == nil {
		notifyRatePlanPrices(ctx, prop.ID, plan.ID)
	}
	return plan, err
}

func saveRateDerivation(ctx context.Context, prop *models.Property, actor *models.User, plan *models.RatePlan, parentID int64, adjustment RateAdjustment) (bool, error) {
	if plan.ParentRatePlanID != nil && *plan.ParentRatePlanID == parentID && plan.Derivation != nil && *plan.Derivation == adjustment.Kind &&
		plan.DerivationValue != nil && plan.DerivationValue.Equal(*adjustment.Value) {
		return false, nil
	}
	cleared, err := clearStandalonePrices(ctx, prop.ID, plan.ID)
	if err != nil {
		return false, err
	}
	plan.ParentRatePlanID, plan.Derivation, plan.DerivationValue = &parentID, &adjustment.Kind, adjustment.Value
	plan.NightlyRate = numeric.FromInt(0)
	if err := model.Save(ctx, plan); err != nil {
		return false, err
	}
	return true, core.LogActivity(ctx, &prop.ID, actor, "rate_plan.derivation_saved", "rate_plan", plan.ID, map[string]any{
		"parent_rate_plan_id": parentID, "derivation": adjustment.Kind, "derivation_value": adjustment.Value, "own_prices_cleared": cleared,
	})
}

func stopFollowing(ctx context.Context, prop *models.Property, actor *models.User, plan *models.RatePlan) (bool, error) {
	if plan.ParentRatePlanID == nil {
		return false, nil
	}
	previous := *plan.ParentRatePlanID
	plan.ParentRatePlanID, plan.Derivation, plan.DerivationValue = nil, nil, nil
	if err := model.Save(ctx, plan); err != nil {
		return false, err
	}
	return true, core.LogActivity(ctx, &prop.ID, actor, "rate_plan.derivation_removed", "rate_plan", plan.ID, map[string]any{"parent_rate_plan_id": previous})
}

func clearStandalonePrices(ctx context.Context, propertyID, planID int64) (int64, error) {
	if _, err := db.Exec(ctx, `delete from rate_occupancy_prices o using daily_rates d
		where o.daily_rate_id = d.id and d.property_id = ? and d.rate_plan_id = ?`, propertyID, planID); err != nil {
		return 0, err
	}
	pkgRes, err := db.Exec(ctx, `delete from package_prices where property_id = ? and rate_plan_id = ?`, propertyID, planID)
	if err != nil {
		return 0, err
	}
	pkgCleared, err := pkgRes.RowsAffected()
	if err != nil {
		return 0, err
	}
	res, err := db.Exec(ctx, `update daily_rates set amount = null where property_id = ? and rate_plan_id = ? and amount is not null`, propertyID, planID)
	if err != nil {
		return 0, err
	}
	dailyCleared, err := res.RowsAffected()
	return dailyCleared + pkgCleared, err
}
