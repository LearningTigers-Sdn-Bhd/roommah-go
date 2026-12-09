package kioskwalkinquotes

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
		return kioskapi.Error(http.StatusUnprocessableEntity, "no_room_available", "Enter valid stay dates, guests, and child ages.")
	}
	search, ok := kiosk.ParseWalkInSearch(body, false)
	if !ok {
		return kioskapi.Error(http.StatusUnprocessableEntity, "no_room_available", "Enter valid stay dates, guests, and child ages.")
	}
	quote, err := kiosk.QuoteWalkIn(r, guards.CurrentProperty(r), search)
	if err != nil {
		return web.Fail(err)
	}
	return kioskapi.JSON(quote)
}
