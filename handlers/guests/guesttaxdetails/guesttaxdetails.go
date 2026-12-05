package guesttaxdetails

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/einvoice"
	"app/actions/ledger"
	"app/guards"
	"app/handlers/folio/folioeinvoices"
	"app/models"
)

type guestTaxForm struct {
	TIN            string                      `json:"tin"`
	DocumentType   models.IdentityDocumentType `json:"document_type"`
	DocumentNumber string                      `json:"document_number"`
	Street         string                      `json:"street"`
	City           string                      `json:"city"`
	Country        string                      `json:"country"`
	State          string                      `json:"state"`
	Postcode       string                      `json:"postcode"`
}

func (f *guestTaxForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.TIN, rule.Max(24)), rule.Field(&f.DocumentType, rule.In("mykad", "passport")),
		rule.Field(&f.DocumentNumber, rule.Max(30)), rule.Field(&f.Street, rule.Max(250)), rule.Field(&f.City, rule.Max(100)),
		rule.Field(&f.Country, rule.Max(2)), rule.Field(&f.State, rule.Max(40)), rule.Field(&f.Postcode, rule.Max(20)))
}

func Update(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	id, err := r.PathInt("guest")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[guestTaxForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.DocumentNumber != "" && !guards.HasPermission(r, models.PermGuestsViewDocuments) {
		return web.Invalid("document_number", "This role cannot change guest identity documents.")
	}
	err = einvoice.SetGuestTaxDetails(r, p, models.CurrentUser(r), id, einvoice.GuestTaxInput{
		TIN: form.TIN, DocumentType: form.DocumentType, DocumentNumber: form.DocumentNumber,
		Street: form.Street, City: form.City, Country: form.Country, Region: form.State, Postcode: form.Postcode,
	})
	if errors.Is(err, ledger.ErrIDDocNumberInvalid) || errors.Is(err, ledger.ErrIDDocTypeInvalid) {
		return web.Invalid("document_number", err.Error())
	}
	if err != nil {
		return folioeinvoices.Failure(err)
	}
	inertia.Flash(r, "toast", "Guest tax details saved.")
	return web.Redirect(fmt.Sprintf("/p/%s/guests/%d", p.Code, id))
}
