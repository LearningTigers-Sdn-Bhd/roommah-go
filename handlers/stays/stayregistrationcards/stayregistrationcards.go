package stayregistrationcards

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/guestapp"
	"app/actions/ledger"
	"app/guards"
	"app/handlers/documents"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	stay, err := model.Query[models.Stay]().
		WhereEq("id", stayID).WhereEq("property_id", prop.ID).
		With("guest", "unit", "unit_type").First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	if q, _ := r.Query[struct {
		Format string `json:"format"`
	}](); q.Format == "pdf" {
		return signedPDF(r, prop.ID, stayID)
	}

	card, err := guestapp.PrepareRegistrationCard(r, prop, stay)
	if err != nil {
		return web.Fail(err)
	}
	preLink, err := core.BuildGuestPreCheckInURL(r, prop, stay.ID)
	if err != nil {
		return web.Fail(err)
	}
	resolved, err := resolveStayPreviewTerms(r, prop, stay)
	if err != nil {
		return web.Fail(err)
	}
	termsChanged, err := guestapp.CardTermsChanged(r, prop, stay, card)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Stays/RegistrationCard", buildShowProps(r, prop, stay, card, resolved, termsChanged, preLink))
}

func resolveStayPreviewTerms(r *web.Request, prop *models.Property, stay models.Stay) (*ledger.ResolvedTerms, error) {
	var requested *models.Locale
	if loc, ok := models.ParseLocale(r.URL.Query().Get("locale")); ok {
		requested = &loc
	}
	resolved, err := ledger.ResolveRegistrationTermsForStay(r, prop, stay, requested)
	if err != nil || resolved == nil {
		return resolved, err
	}
	resolved.Terms.Body = ledger.RenderTermsText(r, prop, resolved.Terms.Body)
	return resolved, nil
}

func buildShowProps(
	r *web.Request,
	prop *models.Property,
	stay models.Stay,
	card models.RegistrationCard,
	resolved *ledger.ResolvedTerms,
	termsChanged bool,
	preLink string,
) inertia.Props {
	guestName, hasGuestEmail := "", false
	if stay.Guest != nil {
		guestName = stay.Guest.Name
		hasGuestEmail = stay.Guest.Email != nil && *stay.Guest.Email != ""
	}
	return inertia.Props{
		"stay": map[string]any{
			"id": stay.ID, "reference": stay.Reference, "guestName": guestName,
			"hasGuestEmail": hasGuestEmail, "arrivalDate": stay.ArrivalDate.String(), "departureDate": stay.DepartureDate.String(),
		},
		"card": map[string]any{
			"id": card.ID, "number": card.Number, "status": card.Status.Badge(), "isSigned": card.Status == models.RegistrationSigned,
			"vehiclePlate": card.VehiclePlate, "expectedArrivalTime": card.ExpectedArrivalTime,
			"remarks": card.Remarks, "signerName": card.SignerName, "snapshot": card.Snapshot,
		},
		"resolvedTerms": resolved,
		"termsChanged":  termsChanged,
		"cardUrl":       fmt.Sprintf("/p/%s/stays/%d/registration-card", prop.Code, stay.ID),
		"guestLink":     preLink,
		"canSendLink":   guards.HasPermission(r, models.PermRegistrationCardSendLink),
		"canVoid":       guards.HasPermission(r, models.PermRegistrationCardVoid),
		"sendLinkUrl":   fmt.Sprintf("/p/%s/stays/%d/pre-check-in-link", prop.Code, stay.ID),
		"voidUrl":       fmt.Sprintf("/p/%s/stays/%d/registration-cards/%d/void", prop.Code, stay.ID, card.ID),
		"stayUrl":       fmt.Sprintf("/p/%s/stays/%d", prop.Code, stay.ID),
	}
}

func signedPDF(r *web.Request, propertyID, stayID int64) *web.Response {
	card, err := model.Query[models.RegistrationCard]().WhereEq("property_id", propertyID).
		WhereEq("stay_id", stayID).WhereEq("status", models.RegistrationSigned).Latest("id").First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	if card.Snapshot == nil || card.SignaturePath == nil {
		return web.Abort(http.StatusNotFound)
	}
	signature, err := storage.GetWithLimit(r, *card.SignaturePath, 512<<10)
	if err != nil {
		return web.Fail(err)
	}
	return documents.Registration(card.Snapshot.V, signature)
}
