package groupreservationpeeks

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions/group"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("group")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	reservation, err := r.PathInt("stay")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusNotFound)
	}
	scope, err := group.Find(r, user.ID, id)
	if db.IsNotFound(err) || errors.Is(err, group.ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	props := scope.Allowed(models.PermReservationsView, r.PathValue("code"))
	if len(props) != 1 {
		return web.Abort(http.StatusNotFound)
	}
	detail, err := group.Peek(r, props[0], reservation)
	if db.IsNotFound(err) || errors.Is(err, group.ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(detail).WithHeader("Cache-Control", "private, no-store")
}
