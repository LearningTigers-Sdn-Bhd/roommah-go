package einvoicemonths

import (
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/einvoice"
	"app/guards"
	"app/handlers/folio/folioeinvoices"
	"app/jobs"
	"app/models"
)

type monthForm struct {
	Month string `json:"month"`
}

func (f *monthForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Month, rule.Required, rule.Regex(`^[0-9]{4}-[0-9]{2}$`)))
}

func Store(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	form, err := r.Validate[monthForm]()
	if err != nil {
		return web.Fail(err)
	}
	month, err := date.Parse(form.Month + "-01")
	if err != nil {
		return web.Invalid("month", "Select a month that has ended.")
	}
	result, err := einvoice.Monthly(r, p, models.CurrentUser(r), month)
	if err != nil {
		return folioeinvoices.Failure(err)
	}
	var failed error
	for _, doc := range result.Documents {
		failed = errors.Join(failed, jobs.QueueEInvoice(r, doc))
	}
	if failed != nil {
		return web.Fail(failed)
	}
	message := fmt.Sprintf("%d monthly summary documents queued.", len(result.Documents))
	if result.AboveLimit > 0 {
		message += fmt.Sprintf(" %d folios above MYR 10,000 require individual e-invoices.", result.AboveLimit)
	}
	inertia.Flash(r, "toast", message)
	return web.Redirect("/p/" + p.Code + "/finance/e-invoices?kind=monthly")
}
