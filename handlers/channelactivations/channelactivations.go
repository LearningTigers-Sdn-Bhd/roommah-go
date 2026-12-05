package channelactivations

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	return toggle(r, true)
}

func Destroy(r *web.Request) *web.Response {
	return toggle(r, false)
}

func toggle(r *web.Request, activate bool) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	connID, err := r.PathInt("connection")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	conn, err := actions.SetChannelConnectionActive(r, prop, models.CurrentUser(r), connID, activate)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, services.ErrChannexNotConfigured) || errors.Is(err, actions.ErrChannelNotSynced) || errors.Is(err, actions.ErrChannelMappingRequired) {
			return web.Invalid("connection", err.Error())
		}
		return web.Fail(err)
	}
	msg := fmt.Sprintf("%s paused.", conn.OTAName)
	if activate {
		msg = fmt.Sprintf("%s is now live.", conn.OTAName)
	}
	inertia.Flash(r, "toast", msg)
	return web.Redirect(fmt.Sprintf("/p/%s/settings/channels", prop.Code))
}
