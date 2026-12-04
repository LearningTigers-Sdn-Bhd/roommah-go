package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func expandUnitsAndBlocks(ctx context.Context) error {
	if err := alterUnitTypesTable(ctx); err != nil {
		return err
	}
	if err := createUnitGroupsTable(ctx); err != nil {
		return err
	}
	if err := alterUnitsTable(ctx); err != nil {
		return err
	}

	return createUnitBlocksTable(ctx)
}

func alterUnitTypesTable(ctx context.Context) error {
	err := schema.Alter(ctx, "unit_types", func(table *schema.Blueprint) {
		table.Text("description").Nullable()
		table.Integer("max_children").Default(0)
		table.Boolean("smoking_allowed").Default(false)
		table.Boolean("pets_allowed").Default(false)
		table.String("print_label").Length(12).Nullable()
		table.Integer("position").Default(0)

		table.Check("unit_types_max_children_check", "max_children >= 0")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "create unique index unit_types_active_name_unique on unit_types (property_id, lower(name)) where archived_at is null")
	return err
}

func createUnitGroupsTable(ctx context.Context) error {
	err := schema.Create(ctx, "unit_groups", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.String("name").Length(80)
		table.Integer("position").Default(0)
		table.Timestamps()

		table.Check("unit_groups_name_nonempty_check", "btrim(name) <> ''")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "create unique index unit_groups_name_unique on unit_groups (property_id, lower(name))")
	return err
}

func alterUnitsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "units", func(table *schema.Blueprint) {
		table.ForeignID("unit_group_id").Nullable().References("unit_groups").NullOnDelete()
		table.Integer("position").Default(0)
		table.Timestamp("archived_at").Nullable()
		table.String("housekeeping_status").Length(20).Default("clean")

		table.Check("units_housekeeping_status_check", "housekeeping_status in ('clean', 'dirty', 'inspected')")
		table.Check("units_name_nonempty_check", "btrim(name) <> ''")
	})
	if err != nil {
		return err
	}

	if _, err := db.Exec(ctx, "alter table units drop constraint if exists units_property_id_name_unique"); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "drop index if exists units_property_id_name_unique"); err != nil {
		return err
	}
	_, err = db.Exec(ctx, "create unique index units_active_name_unique on units (property_id, lower(name)) where archived_at is null")
	return err
}

func createUnitBlocksTable(ctx context.Context) error {
	return schema.Create(ctx, "unit_blocks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("unit_id").Constrained().RestrictOnDelete()
		table.String("reason").Length(24)
		table.Date("starts_on")
		table.Date("ends_on")
		table.String("notes").Length(500).Nullable()
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()

		table.Index("property_id", "starts_on", "ends_on")
		table.Index("unit_id", "completed_at")
		table.Check("unit_blocks_reason_check", "reason in ('maintenance', 'owner_use', 'out_of_order', 'other')")
		table.Check("unit_blocks_dates_check", "ends_on >= starts_on and (ends_on - starts_on) < 365")
		table.Check("unit_blocks_other_notes_check", "reason <> 'other' or (notes is not null and btrim(notes) <> '')")
	})
}
