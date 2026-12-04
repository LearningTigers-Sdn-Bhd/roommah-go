package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGuestsAndStaysTables(ctx context.Context) error {
	if err := createGuestsTable(ctx); err != nil {
		return err
	}
	if err := createStaysTable(ctx); err != nil {
		return err
	}

	return createStayNightsTable(ctx)
}

func createGuestsTable(ctx context.Context) error {
	return schema.Create(ctx, "guests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("email").Nullable()
		table.String("phone").Length(40).Nullable()
		table.Timestamps()

		table.Index("property_id", "email")
	})
}

func createStaysTable(ctx context.Context) error {
	return schema.Create(ctx, "stays", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.String("reference").Length(32)
		table.ForeignID("guest_id").Constrained().RestrictOnDelete()
		table.ForeignID("unit_type_id").Constrained().RestrictOnDelete()
		table.ForeignID("unit_id").Constrained().RestrictOnDelete()
		table.ForeignID("rate_plan_id").Constrained().RestrictOnDelete()
		table.Date("arrival_date")
		table.Date("departure_date")
		table.Integer("adults").Default(1)
		table.String("status").Length(20).Default("confirmed")
		table.Text("notes").Nullable()
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Unique("property_id", "reference")
		table.Index("property_id", "arrival_date")
		table.Check("stays_dates_check", "departure_date > arrival_date")
		table.Check("stays_adults_check", "adults >= 1")
		table.Check("stays_status_check", "status in ('confirmed', 'checked_in', 'checked_out', 'cancelled')")
	})
}

func createStayNightsTable(ctx context.Context) error {
	return schema.Create(ctx, "stay_nights", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("stay_id").Constrained().CascadeOnDelete()
		table.Date("date")
		table.ForeignID("unit_id").Constrained().RestrictOnDelete()
		table.ForeignID("rate_plan_id").Constrained().RestrictOnDelete()
		table.Decimal("base_amount", 12, 2)
		table.Decimal("amount", 12, 2)

		table.Unique("stay_id", "date")
		table.Index("unit_id", "date")
		table.Check("stay_nights_base_amount_check", "base_amount >= 0")
		table.Check("stay_nights_amount_check", "amount >= 0")
	})
}
