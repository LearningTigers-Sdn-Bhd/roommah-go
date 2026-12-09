package kioskwalkins

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/guards"
	"app/handlers/kiosk/kioskapi"
)

func Store(r *web.Request) *web.Response {
	body, err := r.Bind[kiosk.WalkInSearchInput]()
	if err != nil {
		return kioskapi.Error(http.StatusUnprocessableEntity, "no_room_available", "Enter valid stay dates, room type, guests, and child ages.")
	}
	search, ok := kiosk.ParseWalkInSearch(body, true)
	if !ok {
		return kioskapi.Error(http.StatusUnprocessableEntity, "no_room_available", "Enter valid stay dates, room type, guests, and child ages.")
	}
	booked, err := kiosk.BookWalkIn(r, guards.CurrentProperty(r), guards.CurrentKiosk(r), search)
	if err != nil {
		return kioskapi.MapLookupError(err)
	}
	return kioskapi.JSON(booked)
}
