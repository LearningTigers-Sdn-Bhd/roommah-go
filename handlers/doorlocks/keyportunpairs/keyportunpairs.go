package keyportunpairs

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions/doorlocks"
	"app/guards"
)

func Store(r *web.Request) *web.Response {
	device := guards.CurrentKeyportDevice(r)
	prop := guards.CurrentKeyportProperty(r)
	if _, err := doorlocks.RevokeKeyportDevice(r, prop, nil, device.ID); err != nil {
		return web.Fail(err)
	}
	return web.NoContent().WithStatus(http.StatusNoContent)
}
