package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func grantLockPermissions(ctx context.Context) error {
	grants := []struct {
		role models.DefaultRole
		perm models.Permission
	}{
		{models.RoleManager, models.PermLocksView},
		{models.RoleManager, models.PermLocksManage},
		{models.RoleOperations, models.PermLocksView},
	}
	for _, g := range grants {
		_, err := db.Exec(ctx, `
			insert into role_permissions (role_id, permission)
			select r.id, ?
			from roles r
			where r.default_role = ?
			on conflict (role_id, permission) do nothing
		`, string(g.perm), string(g.role))
		if err != nil {
			return err
		}
	}
	return nil
}
