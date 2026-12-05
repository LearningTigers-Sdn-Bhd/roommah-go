package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createChannelTables(ctx context.Context) error {
	steps := []func(context.Context) error{
		createChannelPropertiesTable,
		createChannelConnectionsTable,
		createChannelUnitTypeMappingsTable,
		createChannelRatePlanMappingsTable,
		createChannelOTAMappingsTable,
		createChannelARIChangesTable,
		createChannelBookingRevisionsTable,
		createChannelAlertsTable,
		expandChannelNotificationTypes,
	}
	for _, step := range steps {
		if err := step(ctx); err != nil {
			return err
		}
	}
	return nil
}

func expandChannelNotificationTypes(ctx context.Context) error {
	if _, err := db.Exec(ctx, "alter table notification_preferences drop constraint if exists notification_preferences_notification_type_check"); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `
		alter table notification_preferences add constraint notification_preferences_notification_type_check
		check (notification_type in (
			'booking_created', 'cleaning_assigned', 'unit_needs_maintenance',
			'pre_check_in_completed', 'night_audit_completed',
			'channel_booking_received', 'channel_booking_cancelled',
			'channel_overbooking', 'channel_alert', 'door_lock_failed'
		))
	`)
	return err
}

func createChannelPropertiesTable(ctx context.Context) error {
	return schema.Create(ctx, "channel_properties", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Unique().Constrained().CascadeOnDelete()
		table.String("provider").Length(32).Default("channex")
		table.String("external_property_id").Length(100).Nullable()
		table.String("status").Length(24).Default("not_synced")
		table.Timestamp("paused_until").Nullable()
		table.Timestamp("structure_synced_at").Nullable()
		table.Timestamp("changes_sent_at").Nullable()
		table.Timestamp("full_synced_at").Nullable()
		table.Text("last_error").Nullable()
		table.Timestamps()

		table.Index("external_property_id")
		table.Check("channel_properties_status_check", "status in ('not_synced', 'synced', 'paused', 'error')")
	})
}

func createChannelConnectionsTable(ctx context.Context) error {
	return schema.Create(ctx, "channel_connections", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("channel_property_id").Constrained().CascadeOnDelete()
		table.String("ota_code").Length(32)
		table.String("ota_name").Length(80)
		table.String("channex_code").Length(40)
		table.String("external_channel_id").Length(100).Nullable()
		table.String("external_hotel_id").Length(120).Nullable()
		table.String("airbnb_listing_id").Length(120).Nullable()
		table.String("status").Length(24).Default("draft")
		table.Timestamp("activated_at").Nullable()
		table.Text("last_error").Nullable()
		table.Timestamps()

		table.Unique("channel_property_id", "ota_code")
		table.Check("channel_connections_status_check", "status in ('draft', 'mapped', 'active', 'paused', 'error')")
	})
}

func createChannelUnitTypeMappingsTable(ctx context.Context) error {
	return schema.Create(ctx, "channel_unit_type_mappings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("channel_property_id").Constrained().CascadeOnDelete()
		table.ForeignID("unit_type_id").Constrained().CascadeOnDelete()
		table.String("external_room_type_id").Length(100)
		table.Timestamps()

		table.Unique("channel_property_id", "unit_type_id")
	})
}

func createChannelRatePlanMappingsTable(ctx context.Context) error {
	return schema.Create(ctx, "channel_rate_plan_mappings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("channel_property_id").Constrained().CascadeOnDelete()
		table.ForeignID("rate_plan_id").Constrained().CascadeOnDelete()
		table.ForeignID("unit_type_id").Constrained().CascadeOnDelete()
		table.String("external_rate_plan_id").Length(100)
		table.String("sell_mode").Length(20).Default("per_room")
		table.Timestamps()

		table.Unique("channel_property_id", "rate_plan_id", "unit_type_id")
		table.Index("external_rate_plan_id")
		table.Check("channel_rate_plan_mappings_sell_mode_check", "sell_mode in ('per_room', 'per_person')")
	})
}

func createChannelOTAMappingsTable(ctx context.Context) error {
	return schema.Create(ctx, "channel_ota_mappings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("channel_connection_id").Constrained().CascadeOnDelete()
		table.ForeignID("channel_rate_plan_mapping_id").Constrained().CascadeOnDelete()
		table.Integer("occupancy").Default(2)
		table.String("ota_room_code").Length(120)
		table.String("ota_rate_code").Length(120)
		table.Boolean("is_primary").Default(false)
		table.Timestamps()

		table.Unique("channel_connection_id", "ota_room_code", "ota_rate_code", "occupancy")
	})
}

func createChannelARIChangesTable(ctx context.Context) error {
	return schema.Create(ctx, "channel_ari_changes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("channel_property_id").Constrained().CascadeOnDelete()
		table.ForeignID("unit_type_id").Constrained().CascadeOnDelete()
		table.ForeignID("rate_plan_id").Nullable().Constrained().CascadeOnDelete()
		table.String("kind").Length(20)
		table.Date("date_from")
		table.Date("date_to")
		table.Timestamp("sent_at").Nullable()
		table.String("task_id").Length(120).Nullable()
		table.Integer("attempts").Default(0)
		table.Text("last_error").Nullable()
		table.Timestamp("created_at")

		table.Index("channel_property_id", "sent_at")
		table.Check("channel_ari_changes_kind_check", "kind in ('availability', 'rates', 'restrictions')")
		table.Check("channel_ari_changes_dates_check", "date_to >= date_from")
	})
}

func createChannelBookingRevisionsTable(ctx context.Context) error {
	return schema.Create(ctx, "channel_booking_revisions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("channel_property_id").Constrained().CascadeOnDelete()
		table.ForeignID("channel_connection_id").Nullable().Constrained().NullOnDelete()
		table.String("external_booking_id").Length(120)
		table.String("revision_id").Length(120).Unique()
		table.BigInteger("revision_order").Default(0)
		table.String("kind").Length(20)
		table.JSONB("payload")
		table.Timestamp("processed_at").Nullable()
		table.Timestamp("acknowledged_at").Nullable()
		table.ForeignID("stay_id").Nullable().Constrained().NullOnDelete()
		table.Text("error").Nullable()
		table.Timestamp("created_at")

		table.Index("channel_property_id", "external_booking_id")
		table.Check("channel_booking_revisions_kind_check", "kind in ('new', 'modified', 'cancelled')")
	})
}

func createChannelAlertsTable(ctx context.Context) error {
	return schema.Create(ctx, "channel_alerts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("channel_property_id").Constrained().CascadeOnDelete()
		table.String("event").Length(40)
		table.String("external_booking_id").Length(120).Nullable()
		table.String("revision_id").Length(120).Nullable()
		table.JSONB("payload")
		table.Timestamp("resolved_at").Nullable()
		table.Timestamp("created_at")

		table.Index("channel_property_id", "resolved_at")
	})
}
