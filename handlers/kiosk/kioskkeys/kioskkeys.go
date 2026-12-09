package kioskkeys

import (
	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/guards"
	"app/handlers/kiosk/kioskapi"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	stay, fail := kioskapi.LookupStay(r, kiosk.StayLookupOptions{
		Statuses:     []models.StayStatus{models.StayCheckedIn},
		OwnKioskOnly: true,
	})
	if fail != nil {
		return fail
	}
	res, err := kiosk.GetStayPin(r, guards.CurrentProperty(r), stay)
	if err != nil {
		return web.Fail(err)
	}
	return kioskapi.JSON(res)
}
