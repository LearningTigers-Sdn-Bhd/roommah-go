package doorpasscoderetries

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	id, err := r.PathInt("passcode")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := actions.RetryDoorPasscode(r, prop, models.CurrentUser(r), id); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		inertia.Flash(r, "toast", "Retry failed: "+err.Error())
		return web.Redirect(fmt.Sprintf("/p/%s/settings/door-locks", prop.Code))
	}
	inertia.Flash(r, "toast", "Door passcode issued.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/door-locks", prop.Code))
}
