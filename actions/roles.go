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
	ErrOwnerRoleLocked   = errors.New("the owner role cannot be modified")
	ErrInvalidPermission = errors.New("one or more permissions are invalid")
	ErrRoleNotFound      = errors.New("role was not found for this property")
)

func SeedDefaultRoles(ctx context.Context, prop *models.Property) error {
	for _, def := range models.AllDefaultRoles() {
		_, err := model.Query[models.Role]().
			WhereEq("property_id", prop.ID).
			WhereEq("default_role", def).
			First(ctx)
		if err == nil {
			continue
		}
		if !db.IsNotFound(err) {
			return err
		}

		role := models.Role{
			PropertyID:  prop.ID,
			Name:        def.Label(),
			DefaultRole: new(def),
		}
		if err := model.Create(ctx, &role); err != nil {
			return err
		}
		if err := replaceRolePermissions(ctx, role.ID, def.DefaultPermissions()); err != nil {
			return err
		}
	}

	return nil
}

func CreateCustomRole(ctx context.Context, prop *models.Property, actor *models.User, actorIsOwner bool, name string, perms []models.Permission) (models.Role, error) {
	if err := validatePermissions(perms); err != nil {
		return models.Role{}, err
	}
	if err := ensureActorHolds(ctx, actorIsOwner, perms); err != nil {
		return models.Role{}, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.Role, error) {
		role := models.Role{
			PropertyID: prop.ID,
			Name:       strings.TrimSpace(name),
		}
		if err := model.Create(ctx, &role); err != nil {
			return models.Role{}, err
		}
		if err := replaceRolePermissions(ctx, role.ID, perms); err != nil {
			return models.Role{}, err
		}

		err := core.LogActivity(ctx, new(prop.ID), actor, "role.created", "role", role.ID, map[string]any{"name": role.Name})
		return role, err
	})
}

func UpdateRolePermissions(ctx context.Context, prop *models.Property, actor *models.User, actorIsOwner bool, roleID int64, perms []models.Permission) (models.Role, error) {
	if err := validatePermissions(perms); err != nil {
		return models.Role{}, err
	}
	if err := ensureActorHolds(ctx, actorIsOwner, perms); err != nil {
		return models.Role{}, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.Role, error) {
		role, err := model.Query[models.Role]().WhereEq("id", roleID).WhereEq("property_id", prop.ID).First(ctx)
		if db.IsNotFound(err) {
			return models.Role{}, ErrRoleNotFound
		}
		if err != nil {
			return models.Role{}, err
		}
		if role.IsOwner() {
			return models.Role{}, ErrOwnerRoleLocked
		}

		if err := replaceRolePermissions(ctx, role.ID, perms); err != nil {
			return models.Role{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "role.updated", "role", role.ID, map[string]any{"name": role.Name})
		return role, err
	})
}

func validatePermissions(perms []models.Permission) error {
	for _, p := range perms {
		if !models.IsValidPermission(p) {
			return ErrInvalidPermission
		}
	}

	return nil
}

func replaceRolePermissions(ctx context.Context, roleID int64, perms []models.Permission) error {
	if _, err := db.Exec(ctx, "delete from role_permissions where role_id = ?", roleID); err != nil {
		return err
	}

	seen := map[models.Permission]bool{}
	for _, p := range perms {
		if seen[p] {
			continue
		}
		seen[p] = true
		if _, err := db.Exec(ctx, "insert into role_permissions (role_id, permission) values (?, ?)", roleID, string(p)); err != nil {
			return err
		}
	}

	return nil
}
