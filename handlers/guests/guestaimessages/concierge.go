package guestaimessages

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/actions/guestapp"
	"app/guards"
	"app/models"
)

func Lobby(r *web.Request) *web.Response {
	prop, err := model.Query[models.Property]().WhereEq("code", strings.ToUpper(r.PathValue("code"))).First(r)
	if db.IsNotFound(err) || (err == nil && prop.Status != models.PropertyLive) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	view, err := guestapp.BuildConciergeGuide(r, &prop)
	if err != nil {
		return web.Fail(err)
	}
	on, err := aiassistant.IsOn(r, &prop, models.AIScopeConcierge)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"guide": map[string]any{
		"propertyName": view.PropertyName, "propertyAddress": view.PropertyAddress, "propertyAbout": view.PropertyAbout,
		"checkInTime": view.CheckInTime, "checkOutTime": view.CheckOutTime, "contactPhone": view.ContactPhone,
		"contactEmail": view.ContactEmail, "houseRules": view.HouseRules, "houseRuleItems": view.HouseRuleItems,
	}}
	if on {
		props["chatUrl"] = "/stay/" + prop.Code + "/ai/messages"
	}
	settings, err := guestapp.LoadConciergeSettings(r, &prop)
	if err != nil {
		return web.Fail(err)
	}
	if settings.WalkInEnabled {
		props["walkInUrl"] = "/stay/" + prop.Code + "/walk-in"
	}
	return inertia.Render("Guest/Lobby", props)
}

func LobbyHistory(r *web.Request) *web.Response {
	return lobbyChat(r, false)
}

func LobbyStore(r *web.Request) *web.Response {
	return lobbyChat(r, true)
}

func lobbyChat(r *web.Request, write bool) *web.Response {
	prop, err := model.Query[models.Property]().WhereEq("code", strings.ToUpper(r.PathValue("code"))).First(r)
	if db.IsNotFound(err) || (err == nil && prop.Status != models.PropertyLive) {
		return chatFailure(aiassistant.ErrThreadUnavailable)
	}
	if err != nil {
		return web.Fail(err)
	}
	access := aiassistant.ThreadAccess{Place: models.AIPlaceConciergeLobby}
	if !write {
		return History(r, &prop, access)
	}
	if failure := guards.LimitAIChat(r, fmt.Sprintf("ai-lobby:%d:%s", prop.ID, r.IP()), 10, time.Minute); failure != nil {
		return failure
	}
	return Answer(r, &prop, access, aiassistant.ConciergeQuoteIssuer(&prop), nil)
}

func StayHistory(r *web.Request) *web.Response {
	guest := guards.CurrentGuestStay(r)
	return History(r, &guest.Property, aiassistant.ThreadAccess{Place: models.AIPlaceConciergeStay, StayID: &guest.Stay.ID})
}

func StayStore(r *web.Request) *web.Response {
	guest := guards.CurrentGuestStay(r)
	access := aiassistant.ThreadAccess{Place: models.AIPlaceConciergeStay, StayID: &guest.Stay.ID}
	if failure := guards.LimitAIChat(r, fmt.Sprintf("ai-stay:%d:%d", guest.Property.ID, guest.Stay.ID), 20, time.Minute); failure != nil {
		return failure
	}
	return Answer(r, &guest.Property, access, aiassistant.ConciergeQuoteIssuer(&guest.Property), nil)
}
