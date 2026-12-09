package kioskbookings

import (
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/guards"
	"app/handlers/kiosk/kioskapi"
)

type findBody struct {
	Reference string `json:"reference"`
	QRToken   string `json:"qr_token"`
}

func Store(r *web.Request) *web.Response {
	if blocked := kioskapi.CheckLookupLockout(r); blocked != nil {
		return blocked
	}
	body, err := r.Bind[findBody]()
	if err != nil {
		kioskapi.RecordLookupMiss(r)
		return kioskapi.Error(http.StatusNotFound, "booking_not_found", kiosk.ErrBookingNotFound.Error())
	}
	prop := guards.CurrentProperty(r)
	device := guards.CurrentKiosk(r)

	var view kiosk.BookingView
	switch {
	case strings.TrimSpace(body.Reference) != "":
		view, err = kiosk.FindByReference(r, prop, device, body.Reference)
	case strings.TrimSpace(body.QRToken) != "":
		view, err = kiosk.FindByQRToken(r, prop, device, body.QRToken)
	default:
		kioskapi.RecordLookupMiss(r)
		return kioskapi.Error(http.StatusNotFound, "booking_not_found", kiosk.ErrBookingNotFound.Error())
	}
	if err != nil {
		kioskapi.RecordLookupMiss(r)
		return kioskapi.MapLookupError(err)
	}
	return kioskapi.JSON(view)
}
