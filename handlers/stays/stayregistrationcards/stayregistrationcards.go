package stayregistrationcards

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/guestapp"
	"app/guards"
	"app/handlers/documents"
	"app/models"
	"go.laravel.com/storage"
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

	guestName := ""
	hasGuestEmail := false
	if stay.Guest != nil {
		guestName = stay.Guest.Name
		hasGuestEmail = stay.Guest.Email != nil && *stay.Guest.Email != ""
	}

	return inertia.Render("Stays/RegistrationCard", inertia.Props{
		"stay": map[string]any{
			"id":            stay.ID,
			"reference":     stay.Reference,
			"guestName":     guestName,
			"hasGuestEmail": hasGuestEmail,
			"arrivalDate":   stay.ArrivalDate.String(),
			"departureDate": stay.DepartureDate.String(),
		},
		"card": map[string]any{
			"id":                  card.ID,
			"number":              card.Number,
			"status":              card.Status.Badge(),
			"isSigned":            card.Status == models.RegistrationSigned,
			"vehiclePlate":        card.VehiclePlate,
			"expectedArrivalTime": card.ExpectedArrivalTime,
			"remarks":             card.Remarks,
			"signerName":          card.SignerName,
			"snapshot":            card.Snapshot,
		},
		"guestLink":   preLink,
		"canSendLink": guards.HasPermission(r, models.PermRegistrationCardSendLink),
		"canVoid":     guards.HasPermission(r, models.PermRegistrationCardVoid),
		"sendLinkUrl": fmt.Sprintf("/p/%s/stays/%d/pre-check-in-link", prop.Code, stay.ID),
		"voidUrl":     fmt.Sprintf("/p/%s/stays/%d/registration-cards/%d/void", prop.Code, stay.ID, card.ID),
		"stayUrl":     fmt.Sprintf("/p/%s/stays/%d", prop.Code, stay.ID),
	})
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
