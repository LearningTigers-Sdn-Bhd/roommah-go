package staffdeactivations

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	userID, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}

	role := appmiddleware.CurrentRole(r)
	isOwner := role != nil && role.IsOwner()

	if err := actions.DeactivateStaff(r, prop, models.CurrentUser(r), isOwner, userID); err != nil {
		switch {
		case errors.Is(err, actions.ErrCannotDeactivateSelf),
			errors.Is(err, actions.ErrLastActiveOwner),
			errors.Is(err, actions.ErrOnlyOwnerAssignsOwner),
			errors.Is(err, actions.ErrStaffNotActive):
			return web.Invalid("staff", err.Error())
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Staff member deactivated.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/staff", prop.Code))
}

func Destroy(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	userID, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}

	role := appmiddleware.CurrentRole(r)
	isOwner := role != nil && role.IsOwner()

	if err := actions.ReactivateStaff(r, prop, models.CurrentUser(r), isOwner, userID); err != nil {
		if errors.Is(err, actions.ErrOnlyOwnerAssignsOwner) {
			return web.Invalid("staff", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Staff member reactivated.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/staff", prop.Code))
}
