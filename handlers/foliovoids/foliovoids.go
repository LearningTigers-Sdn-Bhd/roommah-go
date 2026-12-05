package foliovoids

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type StoreVoid struct {
	Reason string `json:"reason"`
}

func (f *StoreVoid) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Max(500)),
	)
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreVoid]()
	if err != nil {
		return web.Fail(err)
	}

	folio, err := ledger.VoidFolio(r, prop, models.CurrentUser(r), stayID, form.Reason)
	if err != nil {
		switch {
		case db.IsNotFound(err):
			return web.Abort(http.StatusNotFound)
		case errors.Is(err, ledger.ErrVoidReasonRequired),
			errors.Is(err, ledger.ErrFolioNotOpen),
			errors.Is(err, ledger.ErrBalanceNotZero),
			errors.Is(err, ledger.ErrFolioHasPayments),
			errors.Is(err, ledger.ErrBusinessDateClosed),
			errors.Is(err, ledger.ErrBusinessDateAuditing):
			return web.Invalid("folio", err.Error())
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Folio %s voided.", folio.Number))
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}
