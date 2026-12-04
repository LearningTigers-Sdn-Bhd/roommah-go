package actions

import (
	"context"
	"errors"

	"go.laravel.com/db"

	appmiddleware "app/middleware"
	"app/models"
)

var ErrRoleExceedsActor = errors.New("you can only give permissions you hold yourself")

// ensureActorHolds stops a non-owner from handing out permissions they do not have, which would let a manager
// with staff.manage create someone more powerful than themselves. The permissions come from the request context.
func ensureActorHolds(ctx context.Context, actorIsOwner bool, perms []models.Permission) error {
	if actorIsOwner {
		return nil
	}
	for _, p := range perms {
		if !appmiddleware.HasPermission(ctx, p) {
			return ErrRoleExceedsActor
		}
	}

	return nil
}

func ensureActorHoldsRole(ctx context.Context, actorIsOwner bool, role models.Role) error {
	if actorIsOwner {
		return nil
	}
	rows, err := db.Select[string](ctx, "select permission from role_permissions where role_id = ?", role.ID)
	if err != nil {
		return err
	}
	perms := make([]models.Permission, len(rows))
	for i, p := range rows {
		perms[i] = models.Permission(p)
	}

	return ensureActorHolds(ctx, false, perms)
}
