package actions

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrCannotDeactivateSelf = errors.New("you cannot deactivate your own account")
	ErrLastActiveOwner      = errors.New("a property must keep at least one active owner")
	ErrStaffNotActive       = errors.New("this staff member is not active at this property")
)

func DeactivateStaff(ctx context.Context, prop *models.Property, actor *models.User, actorIsOwner bool, targetUserID int64) error {
	if actor != nil && actor.ID == targetUserID {
		return ErrCannotDeactivateSelf
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		membership, err := lockMembership(ctx, prop.ID, targetUserID)
		if db.IsNotFound(err) || !membership.IsActive() {
			return ErrStaffNotActive
		}
		if err != nil {
			return err
		}
		if err := guardOwnerDeactivation(ctx, prop.ID, membership.RoleID, targetUserID, actorIsOwner); err != nil {
			return err
		}

		now := date.Now(ctx)
		membership.DeactivatedAt = &now
		if err := model.Save(ctx, &membership); err != nil {
			return err
		}

		remaining, err := db.SelectOne[int64](ctx, "select count(*) from property_memberships where user_id = ? and deactivated_at is null", targetUserID)
		if err != nil {
			return err
		}
		if remaining == 0 {
			if _, err := db.Exec(ctx, "update users set deactivated_at = ?, updated_at = ? where id = ?", now, now, targetUserID); err != nil {
				return err
			}
		}

		return core.LogActivity(ctx, new(prop.ID), actor, "staff.deactivated", "user", targetUserID, nil)
	})
}

func ReactivateStaff(ctx context.Context, prop *models.Property, actor *models.User, actorIsOwner bool, targetUserID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		membership, err := lockMembership(ctx, prop.ID, targetUserID)
		if err != nil {
			return err
		}
		if membership.IsActive() {
			return nil
		}

		role, err := model.Find[models.Role](ctx, membership.RoleID)
		if err != nil {
			return err
		}
		if role.IsOwner() && !actorIsOwner {
			return ErrOnlyOwnerAssignsOwner
		}

		membership.DeactivatedAt = nil
		if err := model.Save(ctx, &membership); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "update users set deactivated_at = null, updated_at = ? where id = ?", date.Now(ctx), targetUserID); err != nil {
			return err
		}

		return core.LogActivity(ctx, new(prop.ID), actor, "staff.reactivated", "user", targetUserID, nil)
	})
}

func lockMembership(ctx context.Context, propertyID, userID int64) (models.PropertyMembership, error) {
	return db.SelectOne[models.PropertyMembership](
		ctx,
		"select * from property_memberships where property_id = ? and user_id = ? for update",
		propertyID, userID,
	)
}

func guardOwnerDeactivation(ctx context.Context, propertyID, roleID, targetUserID int64, actorIsOwner bool) error {
	role, err := model.Find[models.Role](ctx, roleID)
	if err != nil {
		return err
	}
	if !role.IsOwner() {
		return nil
	}
	if !actorIsOwner {
		return ErrOnlyOwnerAssignsOwner
	}

	otherOwners, err := db.SelectOne[int64](ctx, `
		select count(*)
		from property_memberships pm
		join roles r on r.id = pm.role_id
		where pm.property_id = ?
			and pm.deactivated_at is null
			and pm.user_id <> ?
			and r.default_role = 'owner'
	`, propertyID, targetUserID)
	if err != nil {
		return err
	}
	if otherOwners == 0 {
		return ErrLastActiveOwner
	}

	return nil
}
