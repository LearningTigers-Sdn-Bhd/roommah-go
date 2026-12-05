package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/actions/access"
	"app/models"
)

// Property access used to fall back to owner rights for a user's home property when no membership existed.
// That fallback is gone, so give those users the owner membership they were effectively using.
func backfillHomePropertyOwners(ctx context.Context) error {
	props, err := db.Select[models.Property](ctx, `
		select distinct p.* from properties p
		join users u on u.property_id = p.id
		where not exists (select 1 from property_memberships pm where pm.user_id = u.id and pm.property_id = p.id)
	`)
	if err != nil {
		return err
	}

	for i := range props {
		if err := access.SeedDefaultRoles(ctx, &props[i]); err != nil {
			return err
		}
	}

	_, err = db.Exec(ctx, `
		insert into property_memberships (property_id, user_id, role_id, created_at, updated_at)
		select u.property_id, u.id, r.id, now(), now()
		from users u
		join roles r on r.property_id = u.property_id and r.default_role = 'owner'
		where not exists (select 1 from property_memberships pm where pm.user_id = u.id and pm.property_id = u.property_id)
	`)
	return err
}
