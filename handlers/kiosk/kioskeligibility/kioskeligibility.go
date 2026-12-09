package kioskeligibility

import (
	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/guards"
	"app/handlers/kiosk/kioskapi"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	stay, fail := kioskapi.LookupStay(r, kiosk.StayLookupOptions{
		Statuses: []models.StayStatus{models.StayConfirmed},
		Early:    true,
	})
	if fail != nil {
		return fail
	}
	view, err := kiosk.CheckEligibility(r, guards.CurrentProperty(r), stay)
	if err != nil {
		return web.Fail(err)
	}
	return kioskapi.JSON(view)
}
