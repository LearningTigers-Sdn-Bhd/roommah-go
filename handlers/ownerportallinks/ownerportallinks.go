package ownerportallinks

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	linkID, err := r.PathInt("link")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := actions.AcceptUnitOwnerLink(r, models.CurrentUser(r), linkID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Property link accepted.")
	return web.Redirect("/owner")
}

func Destroy(r *web.Request) *web.Response {
	linkID, err := r.PathInt("link")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := actions.DeclineUnitOwnerLink(r, models.CurrentUser(r), linkID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Property invitation declined.")
	return web.Redirect("/owner")
}
