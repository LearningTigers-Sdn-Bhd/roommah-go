package auditexceptiondismissals

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/operations/auditresponses"
	"app/models"
)

type dismissForm struct {
	Reason string `json:"reason"`
}

func (f *dismissForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Max(500)))
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("exception")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[dismissForm]()
	if err != nil {
		return web.Fail(err)
	}
	return auditresponses.Action(ledger.DismissAuditException(r, guards.CurrentProperty(r), models.CurrentUser(r), id, form.Reason))
}
