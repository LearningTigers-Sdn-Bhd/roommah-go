package auditstayfixes

import (
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/operations/auditresponses"
	"app/models"
)

type fixForm struct {
	Fix ledger.AuditReadinessFix `json:"fix"`
	Fee *numeric.Decimal         `json:"fee"`
}

func (f *fixForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Fix, rule.Required, rule.In(ledger.AuditFixAssign, ledger.AuditFixNoShow, ledger.AuditFixExtend)))
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[fixForm]()
	if err != nil {
		return web.Fail(err)
	}
	return auditresponses.Action(ledger.FixAuditStay(r, guards.CurrentProperty(r), models.CurrentUser(r), id, form.Fix, form.Fee))
}
