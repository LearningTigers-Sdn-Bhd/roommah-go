package guestconcierge

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/einvoice"
	"app/guards"
	"app/jobs"
	"app/models"
)

type buyerForm einvoice.GuestBuyerDetails

func (f *buyerForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.IDType, rule.Required, rule.In("NRIC", "PASSPORT")),
		rule.Field(&f.IDValue, rule.Required, rule.Max(40)),
		rule.Field(&f.TIN, rule.Max(20)),
		rule.Field(&f.Address, rule.Max(150)),
		rule.Field(&f.City, rule.Required, rule.Max(50)),
		rule.Field(&f.Postcode, rule.Max(15)),
		rule.Field(&f.CountryCode, rule.Required, rule.Max(2)),
		rule.Field(&f.StateCode, rule.Max(2)),
		rule.Field(&f.Phone, rule.Max(30)),
		rule.Field(&f.Email, rule.Email, rule.Max(120)),
	)
}

func ShowEInvoice(r *web.Request) *web.Response {
	gs := guards.CurrentGuestStay(r)
	view, err := einvoice.GuestFolioEInvoice(r, &gs.Property, gs.Stay)
	if err != nil {
		return web.Fail(err)
	}
	if !view.CanRequest && view.Status == "" {
		return web.Abort(http.StatusNotFound)
	}
	link, err := stayActionURL(r, "guest.concierge.show")
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Guest/EInvoice", inertia.Props{
		"propertyName": gs.Property.Name, "state": view, "stayUrl": link, "submitUrl": r.URL.RequestURI(),
		"idTypes": []models.EnumOption{{Value: "NRIC", Label: "MyKad"}, {Value: "PASSPORT", Label: "Passport"}},
	}).WithHeader("Cache-Control", "no-store").WithHeader("Referrer-Policy", "no-referrer")
}

func RequestEInvoice(r *web.Request) *web.Response {
	gs := guards.CurrentGuestStay(r)
	form, err := r.Validate[buyerForm]()
	if err != nil {
		return web.Fail(err)
	}
	row, err := einvoice.PrepareGuestFolio(r, &gs.Property, gs.Stay, einvoice.GuestBuyerDetails(form))
	switch {
	case errors.Is(err, einvoice.ErrGuestInvoiceBuyer), errors.Is(err, einvoice.ErrGuestInvoiceWindow):
		return web.Invalid("einvoice", err.Error())
	case errors.Is(err, einvoice.ErrDocument), errors.Is(err, einvoice.ErrUnavailable), db.IsNotFound(err):
		return web.Invalid("einvoice", "This stay does not have a closed folio eligible for an e-invoice. Ask your host for help.")
	case err != nil:
		return web.Fail(err)
	}
	if err := jobs.QueueEInvoice(r, row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Your e-invoice request was received.")
	return web.Redirect(r.URL.RequestURI())
}
