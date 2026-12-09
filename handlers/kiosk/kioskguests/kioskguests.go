package kioskguests

import (
	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/guards"
	"app/handlers/kiosk/kioskapi"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	body, err := r.Bind[kiosk.GuestCorrectionInput]()
	if err != nil {
		return kioskapi.JSON(map[string]bool{"accepted": false})
	}
	stay, fail := kioskapi.LookupStay(r, kiosk.StayLookupOptions{
		Statuses: []models.StayStatus{models.StayConfirmed},
		Early:    true,
	})
	if fail != nil {
		return fail
	}
	accepted, err := kiosk.CorrectGuest(r, guards.CurrentProperty(r), guards.CurrentKiosk(r), stay, body)
	if err != nil {
		return web.Fail(err)
	}
	return kioskapi.JSON(map[string]bool{"accepted": accepted})
}
