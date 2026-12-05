package actions

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrNotInSamePropertyGroup = errors.New("staff member's home property is not in the same property group")
	ErrAlreadyPropertyMember  = errors.New("staff member already has access to this property")
)

func CreatePropertyGroup(ctx context.Context, actor *models.User, name string) (models.PropertyGroup, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.PropertyGroup, error) {
		group := models.PropertyGroup{Name: strings.TrimSpace(name)}
		if err := model.Create(ctx, &group); err != nil {
			return models.PropertyGroup{}, err
		}

		err := core.LogActivity(ctx, nil, actor, "property_group.created", "property_group", group.ID, map[string]any{"name": group.Name})
		return group, err
	})
}

func AddPropertyToGroup(ctx context.Context, actor *models.User, prop *models.Property, groupID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Find[models.PropertyGroup](ctx, groupID); err != nil {
			return err
		}

		locked, err := db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", prop.ID)
		if err != nil {
			return err
		}
		locked.PropertyGroupID = new(groupID)
		if err := model.Save(ctx, &locked); err != nil {
			return err
		}

		return core.LogActivity(ctx, new(locked.ID), actor, "property.group_assigned", "property", locked.ID, map[string]any{"property_group_id": groupID})
	})
}

func GrantPropertyAccess(ctx context.Context, prop *models.Property, actor *models.User, actorIsOwner bool, targetUserID, roleID int64) (models.PropertyMembership, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.PropertyMembership, error) {
		if prop.PropertyGroupID == nil {
			return models.PropertyMembership{}, ErrNotInSamePropertyGroup
		}

		target, err := model.Find[models.User](ctx, targetUserID)
		if err != nil {
			return models.PropertyMembership{}, err
		}
		if target.PropertyID == nil || !target.IsActive() || target.IsUnitOwner {
			return models.PropertyMembership{}, ErrNotInSamePropertyGroup
		}

		homeProp, err := model.Find[models.Property](ctx, *target.PropertyID)
		if err != nil {
			return models.PropertyMembership{}, err
		}
		if homeProp.PropertyGroupID == nil || *homeProp.PropertyGroupID != *prop.PropertyGroupID {
			return models.PropertyMembership{}, ErrNotInSamePropertyGroup
		}

		role, err := model.Query[models.Role]().WhereEq("id", roleID).WhereEq("property_id", prop.ID).First(ctx)
		if db.IsNotFound(err) {
			return models.PropertyMembership{}, ErrRoleNotFound
		}
		if err != nil {
			return models.PropertyMembership{}, err
		}
		if role.IsOwner() && !actorIsOwner {
			return models.PropertyMembership{}, ErrOnlyOwnerAssignsOwner
		}
		if err := ensureActorHoldsRole(ctx, actorIsOwner, role); err != nil {
			return models.PropertyMembership{}, err
		}

		membership := models.PropertyMembership{
			PropertyID: prop.ID,
			UserID:     target.ID,
			RoleID:     role.ID,
		}
		if err := model.Create(ctx, &membership); err != nil {
			if db.IsUniqueViolation(err) {
				return models.PropertyMembership{}, ErrAlreadyPropertyMember
			}
			return models.PropertyMembership{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "staff.access-granted", "user", target.ID, map[string]any{"role": role.Name})
		return membership, err
	})
}
