package portallinks

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/access"
	"app/models"
)

func Store(r *web.Request) *web.Response { return respond(r, true) }

func Destroy(r *web.Request) *web.Response { return respond(r, false) }

func respond(r *web.Request, accept bool) *web.Response {
	id, err := r.PathInt("link")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	err = access.RespondToCompanyInvitation(r, models.CurrentUser(r), id, accept)
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, access.ErrCompanyPortalNotLive):
		return web.Invalid("link", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	return web.Redirect("/portal")
}
