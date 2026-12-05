package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createDoorLockTables(ctx context.Context) error {
	if err := createDoorLockConnectionsTable(ctx); err != nil {
		return err
	}
	if err := createDoorLocksTable(ctx); err != nil {
		return err
	}
	return createDoorPasscodesTable(ctx)
}

func createDoorLockConnectionsTable(ctx context.Context) error {
	return schema.Create(ctx, "door_lock_connections", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Unique().Constrained().CascadeOnDelete()
		table.String("ttlock_username").Length(120)
		table.Text("access_token_encrypted")
		table.Text("refresh_token_encrypted")
		table.Timestamp("token_expires_at")
		table.Boolean("enabled").Default(true)
		table.String("passcode_mode").Length(20).Default("generated")
		table.Integer("passcode_length").Default(6)
		table.String("issue_timing").Length(20).Default("at_check_in")
		table.Timestamp("last_tested_at").Nullable()
		table.Text("last_error").Nullable()
		table.Timestamps()

		table.Check("door_lock_connections_mode_check", "passcode_mode in ('generated', 'custom')")
		table.Check("door_lock_connections_length_check", "passcode_length >= 4 and passcode_length <= 9")
		table.Check("door_lock_connections_timing_check", "issue_timing in ('at_check_in', 'pre_arrival')")
	})
}

func createDoorLocksTable(ctx context.Context) error {
	err := schema.Create(ctx, "door_locks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("unit_id").Nullable().Constrained().NullOnDelete()
		table.BigInteger("ttlock_lock_id")
		table.String("name").Length(120)
		table.Integer("battery_percent").Nullable()
		table.Boolean("has_gateway").Default(false)
		table.Timestamp("synced_at").Nullable()
		table.Timestamps()

		table.Unique("property_id", "ttlock_lock_id")
	})
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, "create unique index door_locks_property_unit_uidx on door_locks (property_id, unit_id) where unit_id is not null")
	return err
}

func createDoorPasscodesTable(ctx context.Context) error {
	return schema.Create(ctx, "door_passcodes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_id").Constrained().CascadeOnDelete()
		table.ForeignID("door_lock_id").Constrained().CascadeOnDelete()
		table.ForeignID("stay_id").Nullable().Constrained().CascadeOnDelete()
		table.String("kind").Length(20)
		table.String("status").Length(20).Default("pending")
		table.Text("code_encrypted").Nullable()
		table.BigInteger("ttlock_passcode_id").Nullable()
		table.String("label").Length(120)
		table.Timestamp("starts_at")
		table.Timestamp("ends_at")
		table.Text("error").Nullable()
		table.Text("revoke_note_encrypted").Nullable()
		table.ForeignID("issued_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("revoked_at").Nullable()
		table.String("idempotency_key").Length(160).Unique()
		table.Timestamps()

		table.Index("property_id", "stay_id")
		table.Index("status", "ends_at")
		table.Check("door_passcodes_kind_check", "kind in ('generated', 'custom')")
		table.Check("door_passcodes_status_check", "status in ('pending', 'active', 'failed', 'revoked', 'expired')")
	})
}
