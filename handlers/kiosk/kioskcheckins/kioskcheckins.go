package kioskcheckins

import (
	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/guards"
	"app/handlers/kiosk/kioskapi"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	stay, fail := kioskapi.LookupStay(r, kiosk.StayLookupOptions{
		Statuses:     []models.StayStatus{models.StayConfirmed, models.StayCheckedIn},
		Early:        true,
		OwnKioskOnly: true,
	})
	if fail != nil {
		return fail
	}
	res, err := kiosk.CheckInStay(r, guards.CurrentProperty(r), guards.CurrentKiosk(r), stay)
	if err != nil {
		return kioskapi.MapLookupError(err)
	}
	return kioskapi.JSON(res)
}
