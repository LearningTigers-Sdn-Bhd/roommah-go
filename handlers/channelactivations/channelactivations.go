package channelactivations

import (
	"app/integrations/channex"
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return toggle(r, true)
}

func Destroy(r *web.Request) *web.Response {
	return toggle(r, false)
}

func toggle(r *web.Request, activate bool) *web.Response {
	prop := guards.CurrentProperty(r)
	connID, err := r.PathInt("connection")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	conn, err := actions.SetChannelConnectionActive(r, prop, models.CurrentUser(r), connID, activate)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, channex.ErrNotConfigured) || errors.Is(err, actions.ErrChannelNotSynced) || errors.Is(err, actions.ErrChannelMappingRequired) {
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
