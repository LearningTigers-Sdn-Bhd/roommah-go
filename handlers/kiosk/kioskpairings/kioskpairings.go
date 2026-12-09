package kioskpairings

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/handlers/kiosk/kioskapi"
)

type pairBody struct {
	PairingCode string  `json:"pairing_code"`
	DeviceName  *string `json:"device_name"`
}

func Store(r *web.Request) *web.Response {
	body, err := r.Bind[pairBody]()
	if err != nil {
		return kioskapi.Error(http.StatusUnauthorized, "kiosk_unauthorized", kiosk.ErrKioskUnauthorized.Error())
	}
	res, err := kiosk.Pair(r, body.PairingCode, body.DeviceName)
	if errors.Is(err, kiosk.ErrKioskUnauthorized) {
		return kioskapi.Error(http.StatusUnauthorized, "kiosk_unauthorized", kiosk.ErrKioskUnauthorized.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return kioskapi.JSON(res)
}
