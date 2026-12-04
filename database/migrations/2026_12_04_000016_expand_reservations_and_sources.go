package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func expandReservationsAndSources(ctx context.Context) error {
	if err := createBookingSourcesTable(ctx); err != nil {
		return err
	}
	if err := alterStaysAndNightsTables(ctx); err != nil {
		return err
	}
	if err := createStayGuestsTable(ctx); err != nil {
		return err
	}

	return createStayRemarksTable(ctx)
}

func createBookingSourcesTable(ctx context.Context) error {
	err := schema.Create(ctx, "booking_sources", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.String("name").Length(60)
		table.String("type").Length(24)
		table.Boolean("is_system").Default(false)
		table.Boolean("is_active").Default(true)
		table.Integer("sort_order").Default(0)
		table.String("badge_icon").Length(32).Nullable()
		table.String("badge_letters").Length(2).Nullable()
		table.String("badge_color").Length(16).Default("gray")
		table.Timestamp("deleted_at").Nullable()
		table.Timestamps()

		table.Check("booking_sources_type_check", "type in ('direct', 'ota', 'company', 'walk_in', 'booking_engine')")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "create unique index booking_sources_active_name_unique on booking_sources (property_id, lower(name)) where deleted_at is null")
	return err
}

func alterStaysAndNightsTables(ctx context.Context) error {
	err := schema.Alter(ctx, "stays", func(table *schema.Blueprint) {
		table.String("short_code").Length(12).Nullable()
		table.ForeignID("booking_source_id").Nullable().References("booking_sources").RestrictOnDelete()
		table.String("external_reference").Length(100).Nullable()
		table.Integer("children").Default(0)
		table.String("restriction_override_reason").Length(500).Nullable()
		table.Timestamp("checked_in_at").Nullable()
		table.Timestamp("checked_out_at").Nullable()
		table.Timestamp("cancelled_at").Nullable()

		table.Check("stays_children_check", "children >= 0")
	})
	if err != nil {
		return err
	}

	if _, err := db.Exec(ctx, "alter table stays drop constraint if exists stays_status_check"); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "alter table stays add constraint stays_status_check check (status in ('confirmed', 'checked_in', 'checked_out', 'cancelled', 'no_show'))"); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "create unique index stays_property_short_code_unique on stays (property_id, short_code) where short_code is not null"); err != nil {
		return err
	}

	return schema.Alter(ctx, "stay_nights", func(table *schema.Blueprint) {
		table.Decimal("extra_amount", 12, 2).Default(0)
		table.Decimal("supplement_amount", 12, 2).Default(0)
		table.Decimal("discount_amount", 12, 2).Default(0)
		table.Decimal("override_amount", 12, 2).Nullable()
		table.String("override_reason").Length(500).Nullable()
	})
}

func createStayGuestsTable(ctx context.Context) error {
	return schema.Create(ctx, "stay_guests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("stay_id").Constrained().CascadeOnDelete()
		table.ForeignID("guest_id").Constrained().RestrictOnDelete()
		table.Boolean("is_primary").Default(false)

		table.Unique("stay_id", "guest_id")
	})
}

func createStayRemarksTable(ctx context.Context) error {
	return schema.Create(ctx, "stay_remarks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("stay_id").Constrained().CascadeOnDelete()
		table.String("kind").Length(20)
		table.String("body").Length(500)
		table.Timestamps()

		table.Unique("stay_id", "kind")
		table.Check("stay_remarks_kind_check", "kind in ('housekeeping', 'dietary', 'package', 'payment')")
	})
}
