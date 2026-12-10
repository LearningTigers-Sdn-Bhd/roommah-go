package folioeinvoices

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/einvoice"
	"app/guards"
	"app/integrations/myinvois"
	"app/jobs"
	"app/models"
)

type SubmitForm struct {
	Key string `json:"idempotency_key"`
}

func (f *SubmitForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Key, rule.Required, rule.Max(100)))
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stay, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[SubmitForm]()
	if err != nil {
		return web.Fail(err)
	}
	row, err := einvoice.PrepareFolio(r, prop, models.CurrentUser(r), stay, form.Key)
	if err != nil {
		return Failure(err)
	}
	return Queue(r, prop, row)
}

func Queue(r *web.Request, p *models.Property, row models.EInvoiceSubmission) *web.Response {
	if err := jobs.QueueEInvoice(r, row); err != nil {
		return Failure(err)
	}
	if row.Status == models.EInvoicePreparing {
		inertia.Flash(r, "toast", "E-invoice queued.")
	}
	return web.Redirect(Path(p, row.ID))
}

func Path(p *models.Property, id int64) string {
	return fmt.Sprintf("/p/%s/finance/e-invoices/%d", p.Code, id)
}

func Failure(err error) *web.Response {
	var providerError *myinvois.APIError
	switch {
	case errors.As(err, &providerError), errors.Is(err, einvoice.ErrUnavailable), errors.Is(err, einvoice.ErrBuyer),
		errors.Is(err, einvoice.ErrCompanyBuyer),
		errors.Is(err, einvoice.ErrDocument), errors.Is(err, einvoice.ErrNothingToCancel),
		errors.Is(err, einvoice.ErrNothingToCredit), errors.Is(err, einvoice.ErrEmail),
		errors.Is(err, einvoice.ErrMonth), errors.Is(err, einvoice.ErrLiveConfirmation),
		errors.Is(err, myinvois.ErrSigningCertificate):
		return web.Invalid("einvoice", err.Error())
	default:
		return web.Fail(err)
	}
}
