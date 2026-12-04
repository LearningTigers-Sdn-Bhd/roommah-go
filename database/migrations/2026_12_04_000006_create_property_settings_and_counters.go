package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPropertySettingsAndCounters(ctx context.Context) error {
	if err := createPropertyCodeCountersTable(ctx); err != nil {
		return err
	}
	if err := alterPropertiesTable(ctx); err != nil {
		return err
	}

	return createPropertySettingsTable(ctx)
}

func createPropertyCodeCountersTable(ctx context.Context) error {
	return schema.Create(ctx, "property_code_counters", func(table *schema.Blueprint) {
		table.Char("prefix").Length(2).Primary()
		table.Integer("last_number").Default(1100)
	})
}

func alterPropertiesTable(ctx context.Context) error {
	return schema.Alter(ctx, "properties", func(table *schema.Blueprint) {
		table.String("property_type").Length(32).Nullable()
		table.String("status").Length(24).Default("live")
		table.Char("country_code").Length(2).Default("MY")
		table.String("address_line1").Nullable()
		table.String("city").Length(100).Nullable()
		table.String("state_code").Length(60).Nullable()
		table.String("postal_code").Length(20).Nullable()
		table.String("contact_email").Nullable()
		table.String("contact_phone").Length(40).Nullable()
		table.String("legal_name").Nullable()
		table.String("registration_number").Length(80).Nullable()
		table.String("tin").Length(80).Nullable()
		table.Text("about").Nullable()
		table.Timestamp("suspended_at").Nullable()
		table.String("suspended_from_status").Length(24).Nullable()

		table.Check("properties_status_check", "status in ('onboarding', 'pending_approval', 'live', 'suspended')")
		table.Check("properties_type_check", "property_type is null or property_type in ('homestay', 'serviced_apartment', 'vacation_rental', 'villa', 'hotel')")
	})
}

func createPropertySettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "property_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Unique().Constrained().CascadeOnDelete()
		table.String("time_zone").Length(64).Default("Asia/Kuala_Lumpur")
		table.String("default_locale").Length(8).Default("en")
		table.String("check_in_time").Length(5).Default("15:00")
		table.String("check_out_time").Length(5).Default("11:00")
		table.Boolean("auto_assign_units").Default(true)
		table.String("weekend_nights").Length(16).Default("fri_sat")
		table.Boolean("allow_support_access").Default(true)
		table.Boolean("allow_support_money_corrections").Default(true)
		table.Timestamps()

		table.Check("property_settings_locale_check", "default_locale in ('en', 'ms')")
		table.Check("property_settings_weekend_check", "weekend_nights in ('fri_sat', 'sat_sun')")
	})
}
