package core

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func ActiveUserPropertyIDs(ctx context.Context, userID int64) ([]int64, error) {
	return db.Select[int64](ctx, `
		select distinct pm.property_id
		from property_memberships pm
		join properties p on p.id = pm.property_id
		where pm.user_id = ? and pm.deactivated_at is null and p.status <> 'suspended'
		order by pm.property_id
	`, userID)
}

func UserHasPropertyPermission(ctx context.Context, propertyID, userID int64, perm models.Permission) (bool, error) {
	membership, err := model.Query[models.PropertyMembership]().
		WhereEq("property_id", propertyID).
		WhereEq("user_id", userID).
		With("role").
		First(ctx)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !membership.IsActive() || membership.Role == nil {
		return false, nil
	}
	if membership.Role.IsOwner() {
		return true, nil
	}
	return db.SelectOne[bool](ctx, `
		select exists(select 1 from role_permissions where role_id = ? and permission = ?)
	`, membership.Role.ID, string(perm))
}
