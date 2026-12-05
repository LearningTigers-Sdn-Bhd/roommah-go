package paymentvoids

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

type StorePaymentVoid struct {
	Notes          *string `json:"notes"`
	IdempotencyKey string  `json:"idempotency_key"`
}

func (f *StorePaymentVoid) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Notes, rule.Max(500)),
		rule.Field(&f.IdempotencyKey, rule.Required, rule.Max(100)),
	)
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	paymentID, err := r.PathInt("payment")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StorePaymentVoid]()
	if err != nil {
		return web.Fail(err)
	}

	res, err := ledger.VoidPayment(r, prop, models.CurrentUser(r), stayID, paymentID, form.IdempotencyKey, form.Notes)
	if err != nil {
		switch {
		case db.IsNotFound(err):
			return web.Abort(http.StatusNotFound)
		case errors.Is(err, ledger.ErrNotRefundable),
			errors.Is(err, ledger.ErrFolioNotOpen),
			errors.Is(err, ledger.ErrBusinessDateClosed),
			errors.Is(err, ledger.ErrBusinessDateAuditing),
			errors.Is(err, ledger.ErrVoidHasRefund),
			errors.Is(err, ledger.ErrVoidNotSameDay),
			errors.Is(err, ledger.ErrOnlinePaymentCannotVoid):
			return web.Invalid("void", err.Error())
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Payment voided (%s).", res.Payment.DocumentNumber()))
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}
