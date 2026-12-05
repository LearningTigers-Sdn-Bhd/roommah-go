package deviceverificationresends

import (
	"go.laravel.com/web"

	"app/actions/access"
	"app/handlers/access/deviceverifications"
)

func Store(r *web.Request) *web.Response {
	user := deviceverifications.PendingUser(r)
	if user == nil {
		return web.RedirectRoute("login")
	}

	sent, err := access.SendNewDeviceCode(r, user)
	if err != nil {
		return web.Fail(err)
	}

	if !sent {
		return web.RedirectRoute("login.otp.show").With("toast", map[string]string{
			"type":    "error",
			"message": "Wait a minute before asking for another code.",
		})
	}

	return web.RedirectRoute("login.otp.show").With("toast", map[string]string{
		"type":    "success",
		"message": "A new code is on its way.",
	})
}
