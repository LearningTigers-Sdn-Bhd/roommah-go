package inventory

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrChildPriceMissing = errors.New("set a child price for each age group used by this booking")
	ErrChildAgesInvalid  = errors.New("enter one age from 0 to 17 for each child")
	ErrChildPriceGroups  = errors.New("the age groups changed. Reload the page and try again")
	ErrChildPriceValue   = errors.New("enter a percent above 0 and up to 100, or a fixed amount of 0 or more, using at most two decimal places")
	ErrChildPricePlan    = errors.New("child prices are available on active per-guest base plans")
)

type ChildPriceInput struct {
	AgeGroupID int64                 `json:"age_group_id"`
	Pricing    models.AgeBandPricing `json:"pricing"`
	Value      *numeric.Decimal      `json:"value"`
}

func PlanChildPrices(ctx context.Context, propID, planID int64) ([]models.RatePlanChildPrice, error) {
	return db.Select[models.RatePlanChildPrice](ctx, `select cp.* from rate_plan_child_prices cp
		join rate_plans rp on rp.id = cp.rate_plan_id and rp.property_id = ?
		join property_age_groups g on g.id = cp.age_group_id and g.property_id = rp.property_id and g.active
		where rp.id = ? order by g.min_age`, propID, planID)
}

func SaveChildPrices(ctx context.Context, propertyID, planID int64, actor *models.User, prices []ChildPriceInput) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockRatePlanCatalogue(ctx, propertyID); err != nil {
			return err
		}
		plan, err := lockRatePlan(ctx, propertyID, planID)
		if err != nil {
			return err
		}
		if plan.IsArchived() || plan.ParentRatePlanID != nil || plan.PricingBasis != models.PricingPerGuest {
			return ErrChildPricePlan
		}
		groups, err := core.PropertyAgeGroups(ctx, propertyID)
		if err != nil {
			return err
		}
		if err := validateChildPrices(groups, prices); err != nil {
			return err
		}
		return persistChildPrices(ctx, propertyID, actor, plan, prices)
	})
	if err == nil {
		notifyRatePlanPrices(ctx, propertyID, planID)
	}
	return err
}

func validateChildPrices(groups []models.PropertyAgeGroup, prices []ChildPriceInput) error {
	if prices == nil || len(groups) != len(prices) {
		return ErrChildPriceGroups
	}
	remaining := make(map[int64]bool, len(groups))
	for _, group := range groups {
		remaining[group.ID] = true
	}
	for _, price := range prices {
		if !remaining[price.AgeGroupID] {
			return ErrChildPriceGroups
		}
		delete(remaining, price.AgeGroupID)
		if price.Pricing == models.AgePriceFree {
			continue
		}
		v := price.Value
		if v == nil || !v.Equal(v.Round(2)) || v.Sign() < 0 || v.Cmp(numeric.MustParse("9999999999")) > 0 {
			return ErrChildPriceValue
		}
		if price.Pricing != models.AgePriceFixed && (price.Pricing != models.AgePricePercent || v.Sign() <= 0 || v.Cmp(numeric.FromInt(100)) > 0) {
			return ErrChildPriceValue
		}
	}
	return nil
}

func persistChildPrices(ctx context.Context, propertyID int64, actor *models.User, plan models.RatePlan, prices []ChildPriceInput) error {
	changed := false
	for _, price := range prices {
		if price.Pricing == models.AgePriceFree {
			price.Value = nil
		}
		result, err := db.Exec(ctx, `insert into rate_plan_child_prices (rate_plan_id, age_group_id, pricing, value) values (?, ?, ?, ?)
			on conflict (rate_plan_id, age_group_id) do update set pricing = excluded.pricing, value = excluded.value
			where (rate_plan_child_prices.pricing, rate_plan_child_prices.value) is distinct from (excluded.pricing, excluded.value)`,
			plan.ID, price.AgeGroupID, price.Pricing, price.Value)
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		if err != nil {
			return err
		}
		changed = changed || count > 0
	}
	if plan.NeedsChildPriceReview {
		plan.NeedsChildPriceReview = false
		if err := model.Save(ctx, &plan); err != nil {
			return err
		}
	}
	if changed {
		return core.LogActivity(ctx, &propertyID, actor, "rate_plan.child_prices_updated", "rate_plan", plan.ID, nil)
	}
	return nil
}
