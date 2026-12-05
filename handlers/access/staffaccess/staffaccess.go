package staffaccess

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
	prop := guards.CurrentProperty(r)
	form, err := r.Validate[StoreAccess]()
	if err != nil {
		return web.Fail(err)
	}

	role := guards.CurrentRole(r)
	isOwner := role != nil && role.IsOwner()

	_, err = access.GrantPropertyAccess(r, prop, models.CurrentUser(r), isOwner, form.UserID, form.RoleID)
	if err != nil {
		switch {
		case errors.Is(err, access.ErrNotInSamePropertyGroup), errors.Is(err, access.ErrAlreadyPropertyMember):
			return web.Invalid("user_id", err.Error())
		case errors.Is(err, access.ErrRoleNotFound), errors.Is(err, access.ErrOnlyOwnerAssignsOwner), errors.Is(err, access.ErrRoleExceedsActor):
			return web.Invalid("role_id", err.Error())
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Property access granted.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/staff", prop.Code))
}
