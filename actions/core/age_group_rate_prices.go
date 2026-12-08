package core

import (
	"context"
	"go.laravel.com/db"
)

func SeedPlanChildPrices(ctx context.Context, propertyID, planID int64) error {
	_, err := db.Exec(ctx, `
		insert into rate_plan_child_prices (rate_plan_id, age_group_id, pricing, value)
		select ?, id, case when min_age = 0 then 'free' else 'percent' end, case when min_age <> 0 then 50 end
		from property_age_groups where property_id = ? and active
		on conflict (rate_plan_id, age_group_id) do nothing`, planID, propertyID)
	return err
}

func seedNewAgeGroupPrices(ctx context.Context, propertyID, ageGroupID int64) error {
	if _, err := db.Exec(ctx, `insert into rate_plan_child_prices (rate_plan_id, age_group_id, pricing)
		select id, ?, 'free' from rate_plans
		where property_id = ? and (pricing_basis = 'per_guest' or (pricing_basis = 'package' and package_unit = 'per_guest'))
		on conflict (rate_plan_id, age_group_id) do nothing`, ageGroupID, propertyID); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `update rate_plans set needs_child_price_review = true
		where property_id = ? and (pricing_basis = 'per_guest' or (pricing_basis = 'package' and package_unit = 'per_guest'))`, propertyID)
	return err
}

func removeInactiveAgeGroupPrices(ctx context.Context, propertyID int64) error {
	_, err := db.Exec(ctx, `delete from rate_plan_child_prices cp using property_age_groups g, rate_plans p
		where cp.age_group_id = g.id and g.property_id = ? and not g.active
		and cp.rate_plan_id = p.id and p.property_id = g.property_id`, propertyID)
	return err
}
