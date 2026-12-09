package keyportpairingcodes

import (
	"fmt"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/web"

	"app/actions/doorlocks"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	code, expiresAt, err := doorlocks.CreateKeyportPairingCode(r, prop, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	enc, err := crypt.EncryptString(r, code)
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Flash("keyport.pairing.code."+prop.Code, enc)
	r.Session().Flash("keyport.pairing.expires."+prop.Code, expiresAt.UTC().Format(time.RFC3339))
	return web.Redirect(fmt.Sprintf("/p/%s/settings/door-locks", prop.Code)).WithHeader("Cache-Control", "no-store")
}
