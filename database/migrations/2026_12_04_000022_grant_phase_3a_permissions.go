package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

// Backfill Phase 3a default permissions onto existing default roles (owner gets all permissions dynamically).
func grantPhase3aPermissions(ctx context.Context) error {
	for _, role := range []models.DefaultRole{
		models.RoleManager,
		models.RoleOperations,
		models.RoleCleaning,
		models.RoleFinance,
	} {
		for _, perm := range role.DefaultPermissions() {
			_, err := db.Exec(ctx, `
				insert into role_permissions (role_id, permission)
				select r.id, ?
				from roles r
				where r.default_role = ?
				on conflict (role_id, permission) do nothing
			`, string(perm), string(role))
			if err != nil {
				return err
			}
		}
	}

	return nil
}
