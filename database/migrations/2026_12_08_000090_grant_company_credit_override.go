package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func grantCompanyCreditOverride(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		insert into role_permissions (role_id, permission)
		select id, ? from roles where default_role in (?, ?)
		on conflict (role_id, permission) do nothing
	`, models.PermCompanyCreditOverride, models.RoleOwner, models.RoleManager)
	return err
}
