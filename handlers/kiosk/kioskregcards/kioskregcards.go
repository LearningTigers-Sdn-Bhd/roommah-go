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
	stay, fail := kioskapi.LookupStay(r, kiosk.StayLookupOptions{
		Statuses: []models.StayStatus{models.StayConfirmed},
		Early:    true,
	})
	if fail != nil {
		return fail
	}
	var requested *models.Locale
	if loc, ok := models.ParseAcceptLanguage(r.Header.Get("Accept-Language")); ok {
		requested = &loc
	}
	terms, err := kiosk.GetRegistrationCard(r, guards.CurrentProperty(r), stay, requested)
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
	var requested *models.Locale
	if loc, ok := models.ParseAcceptLanguage(r.Header.Get("Accept-Language")); ok {
		requested = &loc
	}
	signed, err := kiosk.SignRegistrationCard(r, guards.CurrentProperty(r), stay, requested, body.TermsVersion, pngBytes)
	if err != nil {
		return web.Fail(err)
	}
	return kioskapi.JSON(map[string]bool{"signed": signed})
}
