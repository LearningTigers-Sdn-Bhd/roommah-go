package kioskcards

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/handlers/kiosk/kioskapi"
)

func Store(r *web.Request) *web.Response {
	if blocked := kioskapi.CheckLookupLockout(r); blocked != nil {
		return blocked
	}
	kioskapi.RecordLookupMiss(r)
	return kioskapi.Error(http.StatusNotFound, "card_unknown", kiosk.PinOnlyCardRefusalMessage)
}
