package keyportdevices

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/doorlocks"
	"app/guards"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	deviceID, err := r.PathInt("device")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := doorlocks.RemoveKeyportDevice(r, prop, models.CurrentUser(r), deviceID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, doorlocks.ErrKeyportDeviceNotRevoked) {
			return web.Invalid("device", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Computer removed.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/door-locks", prop.Code))
}
