package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/schema"
)

func createPlatformTables(ctx context.Context) error {
	if err := alterUsersForPlatform(ctx); err != nil {
		return err
	}
	if err := createPlatformSettingsTable(ctx); err != nil {
		return err
	}
	if err := createActivityLogsTable(ctx); err != nil {
		return err
	}

	return feature.CreateTable(ctx)
}

func alterUsersForPlatform(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("is_admin").Default(false)
		table.Timestamp("deactivated_at").Nullable()
		table.Boolean("must_change_password").Default(false)
		table.ForeignID("last_property_id").Nullable().References("properties").NullOnDelete()

		table.Check("users_admin_not_staff_check", "not (is_admin and property_id is not null)")
		table.Check("users_admin_not_deactivated_check", "not (is_admin and deactivated_at is not null)")
	})

	return err
}

func createPlatformSettingsTable(ctx context.Context) error {
	err := schema.Create(ctx, "platform_settings", func(table *schema.Blueprint) {
		table.BigInteger("id").Primary()
		table.Boolean("require_go_live_approval").Default(false)
		table.String("media_disk").Length(20).Default("local")
		table.Boolean("ai_booking_website_enabled").Default(false)
		table.Boolean("ai_staff_helper_enabled").Default(false)
		table.Timestamps()

		table.Check("platform_settings_single_row", "id = 1")
		table.Check("platform_settings_media_disk_check", "media_disk in ('local', 'r2')")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "insert into platform_settings (id, created_at, updated_at) values (1, now(), now())")
	return err
}

func createActivityLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "activity_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("causer_id").Nullable().References("users").NullOnDelete()
		table.String("event").Length(80)
		table.String("subject_type").Length(60)
		table.BigInteger("subject_id")
		table.JSONB("properties").Nullable()
		table.Timestamp("created_at").UseCurrent()

		table.Index("property_id", "created_at")
		table.Index("subject_type", "subject_id")
	})
}
