package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addDormBedsAndPricing(ctx context.Context) error {
	if err := addUnitTypeSellUnit(ctx); err != nil {
		return err
	}
	if err := createBedsTable(ctx); err != nil {
		return err
	}
	if err := addUnitBlockBedID(ctx); err != nil {
		return err
	}
	return allowPerBedPricingBasis(ctx)
}

func addUnitTypeSellUnit(ctx context.Context) error {
	return schema.Alter(ctx, "unit_types", func(table *schema.Blueprint) {
		table.String("sell_unit").Length(10).Default("unit")
		table.Check("unit_types_sell_unit_check", "sell_unit in ('unit', 'bed')")
	})
}

func createBedsTable(ctx context.Context) error {
	err := schema.Create(ctx, "beds", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("unit_id").Constrained().RestrictOnDelete()
		table.String("label").Length(30)
		table.Integer("position").Default(0)
		table.String("housekeeping_status").Length(20).Default("clean")
		table.ForeignID("status_changed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("status_changed_at").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Index("unit_id", "position")
		table.Check("beds_label_trimmed_check", "btrim(label) <> '' and label = btrim(label)")
		table.Check("beds_housekeeping_status_check", "housekeeping_status in ('clean', 'dirty', 'inspected')")
	})
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, "create unique index beds_active_label_unique on beds (unit_id, lower(label)) where archived_at is null")
	return err
}

func addUnitBlockBedID(ctx context.Context) error {
	return schema.Alter(ctx, "unit_blocks", func(table *schema.Blueprint) {
		table.ForeignID("bed_id").Nullable().References("beds").RestrictOnDelete()
		table.Index("unit_id", "bed_id")
	})
}

func allowPerBedPricingBasis(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		alter table rate_plans drop constraint rate_plans_pricing_basis_check,
			add constraint rate_plans_pricing_basis_check check (
				(pricing_basis in ('per_unit', 'per_guest', 'per_bed') and day_use_min_hours is null and day_use_max_hours is null
					and day_use_from is null and day_use_until is null)
				or (pricing_basis = 'day_use' and not bookable_online and parent_rate_plan_id is null
					and day_use_min_hours is not null and day_use_max_hours is not null
					and day_use_min_hours between 1 and day_use_max_hours and day_use_max_hours <= 23
					and ((day_use_from is null and day_use_until is null)
						or (day_use_from is not null and day_use_until is not null
							and day_use_from >= 0 and day_use_until < 1440
							and day_use_until - day_use_from >= day_use_min_hours * 60)))
			)
	`)
	return err
}
