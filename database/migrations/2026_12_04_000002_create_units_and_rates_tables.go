package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUnitsAndRatesTables(ctx context.Context) error {
	if err := createUnitTypesTable(ctx); err != nil {
		return err
	}
	if err := createUnitsTable(ctx); err != nil {
		return err
	}
	if err := createRatePlansTable(ctx); err != nil {
		return err
	}

	return createTaxesTable(ctx)
}

func createUnitTypesTable(ctx context.Context) error {
	return schema.Create(ctx, "unit_types", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Integer("max_adults").Default(2)
		table.Integer("base_occupancy").Default(2)
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Index("property_id")
		table.Check("unit_types_max_adults_check", "max_adults >= 1")
		table.Check("unit_types_base_occupancy_check", "base_occupancy >= 1")
	})
}

func createUnitsTable(ctx context.Context) error {
	return schema.Create(ctx, "units", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("unit_type_id").Constrained().RestrictOnDelete()
		table.String("name")
		table.String("status").Length(20).Default("available")
		table.Timestamps()

		table.Unique("property_id", "name")
		table.Index("property_id", "unit_type_id")
		table.Check("units_status_check", "status in ('available', 'maintenance', 'archived')")
	})
}

func createRatePlansTable(ctx context.Context) error {
	return schema.Create(ctx, "rate_plans", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("unit_type_id").Constrained().RestrictOnDelete()
		table.String("name")
		table.Decimal("nightly_rate", 12, 2)
		table.Boolean("active").Default(true)
		table.Timestamps()

		table.Index("property_id", "unit_type_id")
		table.Check("rate_plans_nightly_rate_check", "nightly_rate >= 0")
	})
}

func createTaxesTable(ctx context.Context) error {
	return schema.Create(ctx, "taxes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("code").Length(32)
		table.String("rate_type").Length(16)
		table.Decimal("rate", 8, 2)
		table.Boolean("is_inclusive").Default(false)
		table.Boolean("enabled").Default(true)
		table.Timestamps()

		table.Unique("property_id", "code")
		table.Check("taxes_rate_type_check", "rate_type in ('percent', 'flat')")
		table.Check("taxes_rate_check", "rate >= 0")
	})
}
