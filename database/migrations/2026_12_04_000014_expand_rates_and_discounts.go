package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func expandRatesAndDiscounts(ctx context.Context) error {
	if err := alterRatePlansTable(ctx); err != nil {
		return err
	}
	if err := createRatePlanUnitTypesTable(ctx); err != nil {
		return err
	}
	if err := createDailyRatesTables(ctx); err != nil {
		return err
	}

	return createRatePlanStayDiscountsTable(ctx)
}

func alterRatePlansTable(ctx context.Context) error {
	return schema.Alter(ctx, "rate_plans", func(table *schema.Blueprint) {
		table.Text("description").Nullable()
		table.String("pricing_basis").Length(20).Default("per_unit")
		table.Decimal("extra_adult_amount", 12, 2).Default(0)
		table.Decimal("extra_child_amount", 12, 2).Default(0)
		table.Decimal("single_supplement", 12, 2).Default(0)
		table.Boolean("is_complimentary").Default(false)
		table.Integer("position").Default(0)
		table.Timestamp("archived_at").Nullable()

		table.Check("rate_plans_pricing_basis_check", "pricing_basis in ('per_unit', 'per_guest')")
		table.Check("rate_plans_extra_adult_check", "extra_adult_amount >= 0")
		table.Check("rate_plans_extra_child_check", "extra_child_amount >= 0")
		table.Check("rate_plans_single_supplement_check", "single_supplement >= 0")
	})
}

func createRatePlanUnitTypesTable(ctx context.Context) error {
	err := schema.Create(ctx, "rate_plan_unit_types", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("rate_plan_id").Constrained().CascadeOnDelete()
		table.ForeignID("unit_type_id").Constrained().CascadeOnDelete()
		table.Timestamps()

		table.Unique("rate_plan_id", "unit_type_id")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `
		insert into rate_plan_unit_types (rate_plan_id, unit_type_id, created_at, updated_at)
		select id, unit_type_id, now(), now() from rate_plans
		on conflict (rate_plan_id, unit_type_id) do nothing
	`)
	return err
}

func createDailyRatesTables(ctx context.Context) error {
	err := schema.Create(ctx, "daily_rates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("unit_type_id").Constrained().RestrictOnDelete()
		table.ForeignID("rate_plan_id").Constrained().CascadeOnDelete()
		table.Date("date")
		table.Decimal("amount", 12, 2).Nullable()
		table.Integer("min_stay").Nullable()
		table.Integer("max_stay").Nullable()
		table.Boolean("closed_to_arrival").Default(false)
		table.Boolean("closed_to_departure").Default(false)
		table.Boolean("stop_sell").Default(false)
		table.Timestamps()

		table.Unique("unit_type_id", "rate_plan_id", "date")
		table.Index("property_id", "date")
		table.Check("daily_rates_amount_check", "amount is null or amount >= 0")
		table.Check("daily_rates_min_stay_check", "min_stay is null or min_stay >= 1")
		table.Check("daily_rates_max_stay_check", "max_stay is null or min_stay is null or max_stay >= min_stay")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "rate_occupancy_prices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("daily_rate_id").Constrained().CascadeOnDelete()
		table.Integer("adults")
		table.Decimal("amount", 12, 2)

		table.Unique("daily_rate_id", "adults")
		table.Check("rate_occupancy_adults_check", "adults >= 1")
		table.Check("rate_occupancy_amount_check", "amount >= 0")
	})
}

func createRatePlanStayDiscountsTable(ctx context.Context) error {
	return schema.Create(ctx, "rate_plan_stay_discounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("rate_plan_id").Constrained().CascadeOnDelete()
		table.Integer("min_nights")
		table.String("discount_type").Length(16)
		table.Decimal("value", 12, 2)
		table.Integer("from_night").Default(1)
		table.Timestamps()

		table.Unique("rate_plan_id", "min_nights")
		table.Check("stay_discounts_min_nights_check", "min_nights >= 2")
		table.Check("stay_discounts_type_check", "discount_type in ('percent', 'amount')")
		table.Check("stay_discounts_value_check", "value > 0")
		table.Check("stay_discounts_from_night_check", "from_night >= 1 and from_night <= min_nights")
	})
}
