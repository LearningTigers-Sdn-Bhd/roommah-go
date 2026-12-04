package guestanonymizations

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
	id, err := r.PathInt("guest")
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	if _, err := actions.AnonymizeGuest(r, prop, models.CurrentUser(r), id); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrGuestInHouse) || errors.Is(err, actions.ErrGuestAnonymized) {
			return web.Invalid("guest", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/"+prop.Code+"/guests/"+strconv.FormatInt(id, 10)).With("status", "Guest archived.")
}
