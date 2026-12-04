package staffaccess

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type StoreAccess struct {
	UserID int64 `json:"user_id"`
	RoleID int64 `json:"role_id"`
}

func (f *StoreAccess) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required, rule.Min(1)),
		rule.Field(&f.RoleID, rule.Required, rule.Min(1)),
	)
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	form, err := r.Validate[StoreAccess]()
	if err != nil {
		return web.Fail(err)
	}

	role := appmiddleware.CurrentRole(r)
	isOwner := role != nil && role.IsOwner()

	_, err = actions.GrantPropertyAccess(r, prop, models.CurrentUser(r), isOwner, form.UserID, form.RoleID)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrNotInSamePropertyGroup), errors.Is(err, actions.ErrAlreadyPropertyMember):
			return web.Invalid("user_id", err.Error())
		case errors.Is(err, actions.ErrRoleNotFound), errors.Is(err, actions.ErrOnlyOwnerAssignsOwner), errors.Is(err, actions.ErrRoleExceedsActor):
			return web.Invalid("role_id", err.Error())
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Property access granted.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/staff", prop.Code))
}
