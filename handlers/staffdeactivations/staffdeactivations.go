package staffdeactivations

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	userID, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}

	role := guards.CurrentRole(r)
	isOwner := role != nil && role.IsOwner()

	if err := access.DeactivateStaff(r, prop, models.CurrentUser(r), isOwner, userID); err != nil {
		switch {
		case errors.Is(err, access.ErrCannotDeactivateSelf),
			errors.Is(err, access.ErrLastActiveOwner),
			errors.Is(err, access.ErrOnlyOwnerAssignsOwner),
			errors.Is(err, access.ErrStaffNotActive):
			return web.Invalid("staff", err.Error())
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Staff member deactivated.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/staff", prop.Code))
}

func Destroy(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	userID, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}

	role := guards.CurrentRole(r)
	isOwner := role != nil && role.IsOwner()

	if err := access.ReactivateStaff(r, prop, models.CurrentUser(r), isOwner, userID); err != nil {
		if errors.Is(err, access.ErrOnlyOwnerAssignsOwner) {
			return web.Invalid("staff", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Staff member reactivated.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/staff", prop.Code))
}
