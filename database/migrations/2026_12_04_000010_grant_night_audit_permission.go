package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Roles seeded before night-audit.run existed get it to match the new defaults (owner has every permission already).
func grantNightAuditPermission(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		insert into role_permissions (role_id, permission)
		select r.id, 'night-audit.run'
		from roles r
		where r.default_role in ('manager', 'operations')
		on conflict (role_id, permission) do nothing
	`)
	return err
}
