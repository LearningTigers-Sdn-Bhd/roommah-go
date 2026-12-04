package guestvip

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return toggleVIP(r, true)
}

func Destroy(r *web.Request) *web.Response {
	return toggleVIP(r, false)
}

func toggleVIP(r *web.Request, vip bool) *web.Response {
	id, err := r.PathInt("guest")
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	if _, err := actions.SetGuestVIP(r, prop, models.CurrentUser(r), id, vip); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrGuestAnonymized) {
			return web.Invalid("guest", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/" + prop.Code + "/guests/" + strconv.FormatInt(id, 10))
}
