package einvoicecancellations

import (
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/einvoice"
	"app/guards"
	"app/handlers/folio/folioeinvoices"
	"app/jobs"
	"app/models"
)

type cancelForm struct {
	Reason string `json:"reason"`
}

func (f *cancelForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Max(300)))
}

func Store(r *web.Request) *web.Response {
	property := guards.CurrentProperty(r)
	id, err := r.PathInt("einvoice")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := einvoice.Find(r, property.ID, id); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[cancelForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := einvoice.ReserveCancellation(r, property, models.CurrentUser(r), id, form.Reason); err != nil {
		return folioeinvoices.Failure(err)
	}
	if _, err := queue.Dispatch(r, jobs.CancelEInvoice{PropertyID: property.ID, ID: id}); err != nil {
		return web.Fail(err)
	}
	return web.Redirect(folioeinvoices.Path(property, id))
}
