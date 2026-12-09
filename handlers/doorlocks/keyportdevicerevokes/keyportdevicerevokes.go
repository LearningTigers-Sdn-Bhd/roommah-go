package keyportdevicerevokes

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/doorlocks"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	deviceID, err := r.PathInt("device")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	revoked, err := doorlocks.RevokeKeyportDevice(r, prop, models.CurrentUser(r), deviceID)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	if revoked {
		inertia.Flash(r, "toast", "Computer revoked.")
	} else {
		inertia.Flash(r, "toast", "That computer is already revoked.")
	}
	return web.Redirect(fmt.Sprintf("/p/%s/settings/door-locks", prop.Code))
}
