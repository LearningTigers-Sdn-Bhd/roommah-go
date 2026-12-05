package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func grantChannelPermissions(ctx context.Context) error {
	for _, perm := range []models.Permission{models.PermChannelsView, models.PermChannelsManage} {
		_, err := db.Exec(ctx, `
			insert into role_permissions (role_id, permission)
			select r.id, ?
			from roles r
			where r.default_role = ?
			on conflict (role_id, permission) do nothing
		`, string(perm), string(models.RoleManager))
		if err != nil {
			return err
		}
	}
	return nil
}
