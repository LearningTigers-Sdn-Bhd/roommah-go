package kioskregcards

import (
	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/guards"
	"app/handlers/kiosk/kioskapi"
	"app/models"
)

type signBody struct {
	TermsVersion int    `json:"terms_version"`
	SignaturePNG string `json:"signature_png"`
}

func Show(r *web.Request) *web.Response {
	if _, fail := kioskapi.LookupStay(r, kiosk.StayLookupOptions{
		Statuses: []models.StayStatus{models.StayConfirmed},
		Early:    true,
	}); fail != nil {
		return fail
	}
	terms, err := kiosk.GetRegistrationCard(r, guards.CurrentProperty(r))
	if err != nil {
		return kioskapi.MapLookupError(err)
	}
	return kioskapi.JSON(terms)
}

func Store(r *web.Request) *web.Response {
	body, err := r.Bind[signBody]()
	if err != nil || body.TermsVersion <= 0 {
		return kioskapi.JSON(map[string]bool{"signed": false})
	}
	pngBytes, ok := kiosk.DecodeSignaturePNG(body.SignaturePNG)
	if !ok {
		return kioskapi.JSON(map[string]bool{"signed": false})
	}
	stay, fail := kioskapi.LookupStay(r, kiosk.StayLookupOptions{
		Statuses: []models.StayStatus{models.StayConfirmed},
		Early:    true,
	})
	if fail != nil {
		return fail
	}
	signed, err := kiosk.SignRegistrationCard(r, guards.CurrentProperty(r), stay, body.TermsVersion, pngBytes)
	if err != nil {
		return web.Fail(err)
	}
	return kioskapi.JSON(map[string]bool{"signed": signed})
}
