package trusteddevices

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/access"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	deviceID, err := r.PathInt("device")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	current, err := access.FindTrustedDevice(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if err := access.ForgetTrustedDevice(r, user.ID, deviceID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Device removed from trusted devices.")
	resp := web.Redirect("/account/security")
	if current != nil && current.ID == deviceID {
		resp = resp.WithCookie(access.ClearTrustedDeviceCookie())
	}
	return resp
}
