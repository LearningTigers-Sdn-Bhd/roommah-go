package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTwoFactorAndDeviceTables(ctx context.Context) error {
	if err := alterUsersForTwoFactorAndDeviceCheck(ctx); err != nil {
		return err
	}
	if err := createEmailOTPsTable(ctx); err != nil {
		return err
	}

	return createUserTrustedDevicesTable(ctx)
}

func alterUsersForTwoFactorAndDeviceCheck(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Text("two_factor_secret").Nullable()
		table.Text("two_factor_recovery_codes").Nullable()
		table.Timestamp("two_factor_confirmed_at").Nullable()
		table.BigInteger("two_factor_last_used_step").Nullable()
		table.Boolean("email_device_check").Default(true)
	})
}

func createEmailOTPsTable(ctx context.Context) error {
	return schema.Create(ctx, "email_otps", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.String("code_hash")
		table.SmallInteger("attempts").Default(0)
		table.Timestamp("expires_at")
		table.Timestamp("created_at").UseCurrent()
	})
}

func createUserTrustedDevicesTable(ctx context.Context) error {
	return schema.Create(ctx, "user_trusted_devices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Char("token_hash").Length(64)
		table.String("device_name").Length(100).Nullable()
		table.Timestamp("last_used_at")
		table.Timestamp("expires_at").Index()
		table.Timestamps()

		table.Unique("user_id", "token_hash")
	})
}
