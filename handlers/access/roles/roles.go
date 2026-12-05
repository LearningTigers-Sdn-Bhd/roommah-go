package roles

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/models"
)

type StoreRole struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
}

func (f *StoreRole) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
	)
}

type UpdateRole struct {
	Permissions []string `json:"permissions"`
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Validate[StoreRole]()
	if err != nil {
		return web.Fail(err)
	}

	role, err := access.CreateCustomRole(r, prop, models.CurrentUser(r), actorIsOwner(r), form.Name, toPermissions(form.Permissions))
	if err != nil {
		if errors.Is(err, access.ErrInvalidPermission) || errors.Is(err, access.ErrRoleExceedsActor) {
			return web.Invalid("permissions", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Role %s created.", role.Name))
	return web.Redirect(fmt.Sprintf("/p/%s/settings/staff", prop.Code))
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	roleID, err := r.PathInt("role")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Bind[UpdateRole]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = access.UpdateRolePermissions(r, prop, models.CurrentUser(r), actorIsOwner(r), roleID, toPermissions(form.Permissions))
	if err != nil {
		switch {
		case errors.Is(err, access.ErrOwnerRoleLocked), errors.Is(err, access.ErrRoleNotFound):
			return web.Invalid("role", err.Error())
		case errors.Is(err, access.ErrInvalidPermission), errors.Is(err, access.ErrRoleExceedsActor):
			return web.Invalid("permissions", err.Error())
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Role permissions updated.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/staff", prop.Code))
}

func toPermissions(raw []string) []models.Permission {
	out := make([]models.Permission, 0, len(raw))
	for _, s := range raw {
		out = append(out, models.Permission(s))
	}
	return out
}

func actorIsOwner(r *web.Request) bool {
	role := guards.CurrentRole(r)
	return role != nil && role.IsOwner()
}
