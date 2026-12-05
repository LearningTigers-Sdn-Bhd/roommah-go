package unitownerloginresends

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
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
	portalURL, _ := urls.Route(r, "owner.index")
	if err := owners.ResendUnitOwnerInvitation(r, prop, models.CurrentUser(r), ownerID, portalURL); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, owners.ErrOwnerLinkNotPending) || errors.Is(err, owners.ErrOwnerInviteCooldown) {
			return web.Invalid("login_email", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Portal invitation resent.")
	return web.Redirect("/p/" + prop.Code + "/settings/unit-owners")
}
