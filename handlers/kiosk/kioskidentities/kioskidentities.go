package kioskidentities

import (
	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/guards"
	"app/handlers/kiosk/kioskapi"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	body, err := r.Bind[kiosk.IdentityInput]()
	if err != nil {
		return kioskapi.JSON(kiosk.IdentityResult{Accepted: false})
	}
	if _, _, _, ok := kiosk.ValidateIdentityInput(body); !ok {
		return kioskapi.JSON(kiosk.IdentityResult{Accepted: false})
	}
	stay, fail := kioskapi.LookupStay(r, kiosk.StayLookupOptions{
		Statuses: []models.StayStatus{models.StayConfirmed},
		Early:    true,
	})
	if fail != nil {
		return fail
	}
	res, err := kiosk.SaveIdentity(r, guards.CurrentProperty(r), guards.CurrentKiosk(r), stay, body)
	if err != nil {
		return web.Fail(err)
	}
	return kioskapi.JSON(res)
}
