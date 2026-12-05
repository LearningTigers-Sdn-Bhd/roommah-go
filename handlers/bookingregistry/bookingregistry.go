package bookingregistry

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type Selection struct {
	Active      bool   `json:"active"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	Position    int    `json:"position"`
}

func (f *Selection) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DisplayName, rule.Max(120)),
		rule.Field(&f.Description, rule.Max(500)),
		rule.Field(&f.Position, rule.Min(0), rule.Max(9999)),
	)
}

type Proposal struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func (f *Proposal) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(120)), rule.Field(&f.URL, rule.Required, rule.Max(2048)))
}

func Edit(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	entries, err := actions.BookingRegistryPicks(r, prop.ID, nil)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/BookingRegistry", inertia.Props{
		"base": "/p/" + prop.Code + "/settings/booking-website", "entries": entries,
	})
}

func Update(r *web.Request) *web.Response {
	return saveSelection(r, nil)
}

func UpdateUnitAmenity(r *web.Request) *web.Response {
	unitID, err := strconv.ParseInt(r.PathValue("unitType"), 10, 64)
	if err != nil || unitID < 1 {
		return web.Abort(http.StatusNotFound)
	}
	return saveSelection(r, &unitID)
}

func saveSelection(r *web.Request, unitTypeID *int64) *web.Response {
	entryID, err := strconv.ParseInt(r.PathValue("entry"), 10, 64)
	if err != nil || entryID < 1 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[Selection]()
	if err != nil {
		return web.Fail(err)
	}
	err = actions.SaveBookingRegistryLink(r, appmiddleware.CurrentProperty(r), models.CurrentUser(r), models.BookingRegistryLink{
		UnitTypeID: unitTypeID, EntryID: entryID, Active: form.Active, DisplayName: form.DisplayName, Description: form.Description, Position: form.Position,
	})
	if db.IsNotFound(err) || errors.Is(err, actions.ErrBookingRegistryUnavailable) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func StoreNearby(r *web.Request) *web.Response {
	form, err := r.Validate[Proposal]()
	if err != nil {
		return web.Fail(err)
	}
	err = actions.ProposeNearbyBookingPlace(r, appmiddleware.CurrentProperty(r), models.CurrentUser(r), form.Name, form.URL)
	if errors.Is(err, actions.ErrBookingRegistryChoice) {
		return web.Invalid("url", "Enter a valid HTTPS link for this place.")
	}
	if errors.Is(err, actions.ErrBookingRegistryUnavailable) {
		return web.Invalid("url", "This place is unavailable for selection.")
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
