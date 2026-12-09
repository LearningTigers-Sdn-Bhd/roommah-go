package kioskcheckouts

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/guards"
	"app/handlers/kiosk/kioskapi"
	"app/models"
)

type checkOutBody struct {
	UID *string `json:"uid"`
}

func Store(r *web.Request) *web.Response {
	if r.ContentLength != 0 {
		body, err := r.Bind[checkOutBody]()
		if err != nil && !errors.Is(err, io.EOF) {
			return kioskapi.Error(http.StatusNotFound, "card_unknown", kiosk.PinOnlyCardRefusalMessage)
		}
		if body.UID != nil && strings.TrimSpace(*body.UID) != "" {
			if blocked := kioskapi.CheckLookupLockout(r); blocked != nil {
				return blocked
			}
			kioskapi.RecordLookupMiss(r)
			return kioskapi.Error(http.StatusNotFound, "card_unknown", kiosk.PinOnlyCardRefusalMessage)
		}
	}

	stay, fail := kioskapi.LookupStay(r, kiosk.StayLookupOptions{
		Statuses: []models.StayStatus{models.StayCheckedIn},
		CheckOut: true,
	})
	if fail != nil {
		return fail
	}
	res, err := kiosk.CheckOutStay(r, guards.CurrentProperty(r), guards.CurrentKiosk(r), stay)
	if err != nil {
		return kioskapi.MapLookupError(err)
	}
	return kioskapi.JSON(res)
}
