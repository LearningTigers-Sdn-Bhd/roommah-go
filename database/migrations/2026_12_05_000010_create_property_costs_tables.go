package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPropertyCostsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "property_costs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.String("name").Length(120)
		table.String("category").Length(24)
		table.Decimal("amount", 12, 2)
		table.String("recurrence").Length(16)
		table.Date("starts_on")
		table.Date("ends_on").Nullable()
		table.String("scope").Length(20)
		table.String("allocation").Length(20)
		table.String("notes").Length(300).Nullable()
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Index("property_id", "starts_on")
		table.Check("property_costs_name_check", "name = btrim(name) and name <> ''")
		table.Check("property_costs_amount_check", "amount > 0")
		table.Check("property_costs_category_check", "category in ('utilities', 'maintenance', 'cleaning', 'supplies', 'insurance', 'management', 'other')")
		table.Check("property_costs_recurrence_check", "recurrence in ('once', 'monthly')")
		table.Check("property_costs_scope_check", "scope in ('all_units', 'chosen_units')")
		table.Check("property_costs_allocation_check", "allocation in ('equally', 'by_nights')")
		table.Check("property_costs_dates_check", "ends_on is null or (recurrence = 'monthly' and ends_on >= starts_on)")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "property_cost_units", func(table *schema.Blueprint) {
		table.ForeignID("property_cost_id").References("property_costs").CascadeOnDelete()
		table.ForeignID("unit_id").Constrained().RestrictOnDelete()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()

		table.Primary("property_cost_id", "unit_id")
		table.Index("property_id", "property_cost_id")
	})
}
