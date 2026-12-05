package unitownerloginresends

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	ownerID, err := r.PathInt("owner")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	portalURL, _ := urls.Route(r, "owner.index")
	if err := actions.ResendUnitOwnerInvitation(r, prop, models.CurrentUser(r), ownerID, portalURL); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrOwnerLinkNotPending) || errors.Is(err, actions.ErrOwnerInviteCooldown) {
			return web.Invalid("login_email", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Portal invitation resent.")
	return web.Redirect("/p/" + prop.Code + "/settings/unit-owners")
}
