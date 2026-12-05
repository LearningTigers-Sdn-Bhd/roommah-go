package doorlockunlocks

import (
	"app/integrations/ttlock"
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
	prop := guards.CurrentProperty(r)
	lockID, err := r.PathInt("lock")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := actions.UnlockDoorLock(r, prop, models.CurrentUser(r), lockID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, ttlock.ErrNotConfigured) || errors.Is(err, actions.ErrDoorLockGatewayNeeded) || errors.Is(err, actions.ErrDoorLockNotConnected) {
			return web.Invalid("lock", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Unlock command sent.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/door-locks", prop.Code))
}
