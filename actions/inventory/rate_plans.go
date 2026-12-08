package inventory

import (
	"context"
	"errors"
	"sort"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrRatePlanArchived          = errors.New("archived rate plans cannot be edited")
	ErrRatePlanLastActiveForType = errors.New("each active unit type must keep at least one active rate plan")
	ErrRatePlanPricingInvalid    = errors.New("invalid pricing basis")
	ErrStayDiscountInvalid       = errors.New("stay discount rule is invalid")
	ErrStayDiscountDuplicate     = errors.New("two stay discount rules cannot share the same minimum nights")
)

type RatePlanInput struct {
	DayUse           DayUseRateSettings
	Package          PackageRateSettings
	Name             string
	Description      *string
	PricingBasis     models.PricingBasis
	NightlyRate      numeric.Decimal
	ExtraAdultAmount numeric.Decimal
	ExtraChildAmount numeric.Decimal
	SingleSupplement numeric.Decimal
	IsComplimentary  bool
	UnitTypeIDs      []int64
}

type StayDiscountInput struct {
	MinNights    int
	DiscountType models.StayDiscountType
	Value        numeric.Decimal
	FromNight    int
}

func ensureRatePlanUnitType(ctx context.Context, propertyID, unitTypeID int64, basis models.PricingBasis) error {
	if err := ensureActiveUnitType(ctx, propertyID, unitTypeID); err != nil {
		return err
	}
	if basis == models.PricingDayUse {
		return CheckDayUseUnitType(ctx, propertyID, unitTypeID)
	}
	return nil
}

func CreateRatePlan(ctx context.Context, prop *models.Property, actor *models.User, input RatePlanInput) (models.RatePlan, error) {
	basis := input.PricingBasis
	if basis == "" {
		basis = models.PricingPerUnit
	}
	if !models.IsValidPricingBasis(basis) {
		return models.RatePlan{}, ErrRatePlanPricingInvalid
	}
	if len(input.UnitTypeIDs) == 0 {
		return models.RatePlan{}, ErrUnitTypeInactiveForNew
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.RatePlan, error) {
		if err := lockRatePlanCatalogue(ctx, prop.ID); err != nil {
			return models.RatePlan{}, err
		}
		for _, utID := range input.UnitTypeIDs {
			if err := ensureRatePlanUnitType(ctx, prop.ID, utID, basis); err != nil {
				return models.RatePlan{}, err
			}
		}

		maxPos, err := db.SelectOne[int](ctx, "select coalesce(max(position), 0) from rate_plans where property_id = ?", prop.ID)
		if err != nil {
			return models.RatePlan{}, err
		}

		plan := models.RatePlan{
			PropertyID:       prop.ID,
			UnitTypeID:       input.UnitTypeIDs[0],
			Name:             strings.TrimSpace(input.Name),
			Description:      core.TrimOptional(input.Description),
			PricingBasis:     basis,
			NightlyRate:      input.NightlyRate.Round(2),
			ExtraAdultAmount: input.ExtraAdultAmount.Round(2),
			ExtraChildAmount: input.ExtraChildAmount.Round(2),
			SingleSupplement: input.SingleSupplement.Round(2),
			IsComplimentary:  input.IsComplimentary,
			Position:         maxPos + 1,
			Active:           true,
		}
		if err := applyDayUseRateSettings(&plan, input.DayUse); err != nil {
			return models.RatePlan{}, err
		}
		if err := applyPackageRateSettings(ctx, &plan, input.Package, true); err != nil {
			return models.RatePlan{}, err
		}
		if err := model.Create(ctx, &plan); err != nil {
			return models.RatePlan{}, err
		}
		if err := syncRatePlanUnitTypes(ctx, plan.ID, input.UnitTypeIDs); err != nil {
			return models.RatePlan{}, err
		}
		if plan.UsesChildPrices() {
			if err := core.SeedPlanChildPrices(ctx, prop.ID, plan.ID); err != nil {
				return models.RatePlan{}, err
			}
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "rate_plan.created", "rate_plan", plan.ID, map[string]any{"name": plan.Name})
		return plan, err
	})
}

func UpdateRatePlan(ctx context.Context, prop *models.Property, actor *models.User, planID int64, input RatePlanInput) (models.RatePlan, error) {
	plan, err := db.TransactionValue(ctx, func(ctx context.Context) (models.RatePlan, error) {
		if err := lockRatePlanCatalogue(ctx, prop.ID); err != nil {
			return models.RatePlan{}, err
		}
		plan, err := lockRatePlan(ctx, prop.ID, planID)
		if err != nil {
			return models.RatePlan{}, err
		}
		if err := validateRatePlanUpdate(ctx, prop.ID, &plan, input); err != nil {
			return models.RatePlan{}, err
		}
		oldUsesChild := plan.UsesChildPrices()
		if err := applyRatePlanUpdates(ctx, &plan, input); err != nil {
			return models.RatePlan{}, err
		}
		if err := model.Save(ctx, &plan); err != nil {
			return models.RatePlan{}, err
		}
		if !oldUsesChild && plan.UsesChildPrices() {
			if err := core.SeedPlanChildPrices(ctx, prop.ID, plan.ID); err != nil {
				return models.RatePlan{}, err
			}
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "rate_plan.updated", "rate_plan", plan.ID, map[string]any{"name": plan.Name})
		return plan, err
	})
	if err == nil {
		notifyRatePlanPrices(ctx, prop.ID, plan.ID)
	}
	return plan, err
}

func validateRatePlanUpdate(ctx context.Context, propertyID int64, plan *models.RatePlan, input RatePlanInput) error {
	if plan.IsArchived() {
		return ErrRatePlanArchived
	}
	if input.PricingBasis != "" {
		if !models.IsValidPricingBasis(input.PricingBasis) ||
			(input.PricingBasis == models.PricingDayUse) != (plan.PricingBasis == models.PricingDayUse) ||
			(input.PricingBasis == models.PricingPackage) != (plan.PricingBasis == models.PricingPackage) {
			return ErrRatePlanPricingInvalid
		}
	}
	if err := validateRatePlanLinks(ctx, *plan, input.PricingBasis, input.UnitTypeIDs); err != nil {
		return err
	}
	if len(input.UnitTypeIDs) == 0 {
		return nil
	}
	for _, utID := range input.UnitTypeIDs {
		if err := ensureRatePlanUnitType(ctx, propertyID, utID, plan.PricingBasis); err != nil {
			return err
		}
	}
	plan.UnitTypeID = input.UnitTypeIDs[0]
	return syncRatePlanUnitTypes(ctx, plan.ID, input.UnitTypeIDs)
}

func applyRatePlanUpdates(ctx context.Context, plan *models.RatePlan, input RatePlanInput) error {
	plan.Name = strings.TrimSpace(input.Name)
	plan.Description = core.TrimOptional(input.Description)
	if input.PricingBasis != "" {
		plan.PricingBasis = input.PricingBasis
	}
	if plan.ParentRatePlanID == nil {
		plan.NightlyRate = input.NightlyRate.Round(2)
		plan.ExtraAdultAmount = input.ExtraAdultAmount.Round(2)
		plan.ExtraChildAmount = input.ExtraChildAmount.Round(2)
		plan.SingleSupplement = input.SingleSupplement.Round(2)
	}
	plan.IsComplimentary = input.IsComplimentary
	if err := applyDayUseRateSettings(plan, input.DayUse); err != nil {
		return err
	}
	return applyPackageRateSettings(ctx, plan, input.Package, false)
}

func ArchiveRatePlan(ctx context.Context, prop *models.Property, actor *models.User, planID int64) (models.RatePlan, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.RatePlan, error) {
		if err := lockRatePlanCatalogue(ctx, prop.ID); err != nil {
			return models.RatePlan{}, err
		}
		plan, err := lockRatePlan(ctx, prop.ID, planID)
		if err != nil {
			return models.RatePlan{}, err
		}
		if plan.IsArchived() {
			return plan, nil
		}
		followers, err := activeRateFollowers(ctx, prop.ID, plan.ID)
		if err != nil {
			return models.RatePlan{}, err
		}
		if len(followers) != 0 {
			return models.RatePlan{}, ErrRatePlanHasFollowers
		}

		linkedTypes, err := db.Select[int64](ctx, `
			select rput.unit_type_id
			from rate_plan_unit_types rput
			join unit_types ut on ut.id = rput.unit_type_id
			where rput.rate_plan_id = ? and ut.archived_at is null
		`, plan.ID)
		if err != nil {
			return models.RatePlan{}, err
		}
		for _, utID := range linkedTypes {
			otherActive, err := db.SelectOne[int64](ctx, `
				select count(*)
				from rate_plan_unit_types rput
				join rate_plans rp on rp.id = rput.rate_plan_id
				where rput.unit_type_id = ? and rp.id <> ? and rp.active = true and rp.archived_at is null
			`, utID, plan.ID)
			if err != nil {
				return models.RatePlan{}, err
			}
			if otherActive == 0 {
				return models.RatePlan{}, ErrRatePlanLastActiveForType
			}
		}

		now := date.Now(ctx)
		if _, err := db.Exec(ctx, "update rate_plans set active = false, archived_at = ?, updated_at = ? where id = ?", now, now, plan.ID); err != nil {
			return models.RatePlan{}, err
		}
		plan.Active = false
		plan.ArchivedAt = &now

		err = core.LogActivity(ctx, new(prop.ID), actor, "rate_plan.archived", "rate_plan", plan.ID, map[string]any{"name": plan.Name})
		return plan, err
	})
}

func SaveStayDiscounts(ctx context.Context, prop *models.Property, actor *models.User, planID int64, rules []StayDiscountInput) ([]models.RatePlanStayDiscount, error) {
	if err := validateStayDiscounts(rules); err != nil {
		return nil, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) ([]models.RatePlanStayDiscount, error) {
		plan, err := lockRatePlan(ctx, prop.ID, planID)
		if err != nil {
			return nil, err
		}
		if plan.IsArchived() {
			return nil, ErrRatePlanArchived
		}

		existing, err := model.Query[models.RatePlanStayDiscount]().WhereEq("rate_plan_id", plan.ID).OrderBy("min_nights").Get(ctx)
		if err != nil {
			return nil, err
		}

		sorted := append([]StayDiscountInput(nil), rules...)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].MinNights < sorted[j].MinNights })
		if stayDiscountsMatch(existing, sorted) {
			return existing, nil
		}

		if _, err := db.Exec(ctx, "delete from rate_plan_stay_discounts where rate_plan_id = ?", plan.ID); err != nil {
			return nil, err
		}
		saved := make([]models.RatePlanStayDiscount, 0, len(sorted))
		for _, r := range sorted {
			row := models.RatePlanStayDiscount{
				RatePlanID:   plan.ID,
				MinNights:    r.MinNights,
				DiscountType: r.DiscountType,
				Value:        r.Value.Round(2),
				FromNight:    r.FromNight,
			}
			if err := model.Create(ctx, &row); err != nil {
				return nil, err
			}
			saved = append(saved, row)
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "rate_plan.stay_discounts_updated", "rate_plan", plan.ID, map[string]any{"count": len(saved)})
		return saved, err
	})
}

func validateStayDiscounts(rules []StayDiscountInput) error {
	hundred := numeric.FromInt(100)
	seen := map[int]bool{}
	for _, r := range rules {
		if r.MinNights < 2 || !models.IsValidStayDiscountType(r.DiscountType) {
			return ErrStayDiscountInvalid
		}
		if r.Value.Sign() <= 0 || (r.DiscountType == models.StayDiscountPercent && r.Value.Cmp(hundred) > 0) {
			return ErrStayDiscountInvalid
		}
		if r.FromNight < 1 || r.FromNight > r.MinNights {
			return ErrStayDiscountInvalid
		}
		if seen[r.MinNights] {
			return ErrStayDiscountDuplicate
		}
		seen[r.MinNights] = true
	}
	return nil
}

func stayDiscountsMatch(existing []models.RatePlanStayDiscount, incoming []StayDiscountInput) bool {
	if len(existing) != len(incoming) {
		return false
	}
	for i := range existing {
		if existing[i].MinNights != incoming[i].MinNights ||
			existing[i].DiscountType != incoming[i].DiscountType ||
			!existing[i].Value.Equal(incoming[i].Value.Round(2)) ||
			existing[i].FromNight != incoming[i].FromNight {
			return false
		}
	}
	return true
}

func syncRatePlanUnitTypes(ctx context.Context, planID int64, unitTypeIDs []int64) error {
	if _, err := db.Exec(ctx, "delete from rate_plan_unit_types where rate_plan_id = ?", planID); err != nil {
		return err
	}
	seen := map[int64]bool{}
	for _, utID := range unitTypeIDs {
		if seen[utID] {
			continue
		}
		seen[utID] = true
		if _, err := db.Exec(ctx, `
			insert into rate_plan_unit_types (rate_plan_id, unit_type_id, created_at, updated_at)
			values (?, ?, now(), now()) on conflict do nothing
		`, planID, utID); err != nil {
			return err
		}
	}
	return nil
}
