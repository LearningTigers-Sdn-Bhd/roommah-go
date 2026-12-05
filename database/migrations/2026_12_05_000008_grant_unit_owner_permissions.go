package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func grantUnitOwnerPermissions(ctx context.Context) error {
	grants := map[models.DefaultRole][]models.Permission{
		models.RoleManager: {
			models.PermUnitOwnersView,
			models.PermUnitOwnersManage,
			models.PermOwnerStatementsView,
			models.PermOwnerStatementsManage,
		},
		models.RoleFinance: {
			models.PermUnitOwnersView,
			models.PermOwnerStatementsView,
			models.PermOwnerStatementsManage,
		},
	}

	for role, perms := range grants {
		for _, perm := range perms {
			if _, err := db.Exec(ctx, `
				insert into role_permissions (role_id, permission)
				select r.id, ?
				from roles r
				where r.default_role = ?
				on conflict (role_id, permission) do nothing
			`, string(perm), string(role)); err != nil {
				return err
			}
		}
	}

	return nil
}
