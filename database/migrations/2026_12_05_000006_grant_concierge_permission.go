package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func grantConciergePermission(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		insert into role_permissions (role_id, permission)
		select r.id, ?
		from roles r
		where r.default_role = ?
		on conflict (role_id, permission) do nothing
	`, string(models.PermConciergeManage), string(models.RoleManager))
	return err
}
