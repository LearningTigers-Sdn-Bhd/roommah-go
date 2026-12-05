package doorpasscoderevokes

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
	id, err := r.PathInt("passcode")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := doorlocks.RevokeDoorPasscode(r, prop, models.CurrentUser(r), id); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Door passcode revoked.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/door-locks", prop.Code))
}
