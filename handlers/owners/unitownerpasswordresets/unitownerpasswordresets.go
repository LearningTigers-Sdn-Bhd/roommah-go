package unitownerpasswordresets

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/owners"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	ownerID, err := r.PathInt("owner")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	tempPass, err := owners.ResetUnitOwnerPassword(r, prop, models.CurrentUser(r), ownerID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, owners.ErrOwnerPasswordResetShared) || errors.Is(err, owners.ErrOwnerHasNoLogin) {
			return web.Invalid("login_email", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("Temporary password reset: %s", tempPass))
	return web.Redirect("/p/" + prop.Code + "/settings/unit-owners")
}
