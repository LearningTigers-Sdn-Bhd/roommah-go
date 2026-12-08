package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addBedStaysAndDormStrategy(ctx context.Context) error {
	if err := addStayBedColumns(ctx); err != nil {
		return err
	}
	if err := addStayNightBedColumn(ctx); err != nil {
		return err
	}
	return addDormStrategyColumns(ctx)
}

func addStayBedColumns(ctx context.Context) error {
	err := schema.Alter(ctx, "stays", func(table *schema.Blueprint) {
		table.ForeignID("bed_id").Nullable().References("beds").RestrictOnDelete()
		table.ForeignID("whole_unit_id").Nullable().References("units").RestrictOnDelete()
		table.Index("property_id", "bed_id")
		table.Index("property_id", "whole_unit_id")
		table.Check("stays_day_use_no_bed_check", "stay_type <> 'day_use' or (bed_id is null and whole_unit_id is null)")
	})
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `
		alter table stays drop constraint stays_adults_check,
			add constraint stays_adults_check check (
				adults >= 1 or (stay_type = 'overnight' and adults = 0 and children = 1)
			)
	`)
	return err
}

func addStayNightBedColumn(ctx context.Context) error {
	return schema.Alter(ctx, "stay_nights", func(table *schema.Blueprint) {
		table.ForeignID("bed_id").Nullable().References("beds").RestrictOnDelete()
		table.Index("bed_id", "date")
	})
}

func addDormStrategyColumns(ctx context.Context) error {
	if err := schema.Alter(ctx, "platform_settings", func(table *schema.Blueprint) {
		table.String("default_dorm_strategy").Length(20).Default("bed_as_unit")
		table.Check("platform_settings_dorm_strategy_check", "default_dorm_strategy in ('bed_as_unit', 'native_dorm')")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "channel_properties", func(table *schema.Blueprint) {
		table.String("dorm_strategy").Length(20).Nullable()
		table.Check("channel_properties_dorm_strategy_check", "dorm_strategy is null or dorm_strategy in ('bed_as_unit', 'native_dorm')")
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "channel_unit_type_mappings", func(table *schema.Blueprint) {
		table.String("dorm_strategy").Length(20).Nullable()
		table.Check("channel_unit_type_mappings_dorm_strategy_check", "dorm_strategy is null or dorm_strategy in ('bed_as_unit', 'native_dorm')")
	})
}
