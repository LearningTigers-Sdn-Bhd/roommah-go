package ownerpayouts

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type RecordPayoutForm struct {
	Amount         string  `json:"amount"`
	PaidOn         string  `json:"paid_on"`
	Method         string  `json:"method"`
	Reference      *string `json:"reference"`
	Notes          *string `json:"notes"`
	IdempotencyKey string  `json:"idempotency_key"`
}

func (f *RecordPayoutForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required),
		rule.Field(&f.PaidOn, rule.Required),
		rule.Field(&f.Method, rule.Required, rule.In("bank_transfer", "cash", "cheque", "other")),
		rule.Field(&f.Reference, rule.Max(120)),
		rule.Field(&f.Notes, rule.Max(500)),
		rule.Field(&f.IdempotencyKey, rule.Required, rule.Max(120)),
	)
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	statementID, err := r.PathInt("statement")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[RecordPayoutForm]()
	if err != nil {
		return web.Fail(err)
	}

	amount, err := numeric.Parse(strings.TrimSpace(form.Amount))
	if err != nil {
		return web.Invalid("amount", "Enter a valid decimal amount.")
	}
	paidOn, err := date.Parse(strings.TrimSpace(form.PaidOn))
	if err != nil {
		return web.Invalid("paid_on", "Enter a valid payout date (YYYY-MM-DD).")
	}

	res, err := actions.RecordOwnerPayout(r, prop, models.CurrentUser(r), statementID, actions.OwnerPayoutInput{
		Amount: amount, PaidOn: paidOn, Method: models.OwnerPayoutMethod(form.Method),
		Reference: form.Reference, Notes: form.Notes, IdempotencyKey: form.IdempotencyKey,
	})
	if err != nil {
		return mapPayoutError(err)
	}

	msg := fmt.Sprintf("Payout %s recorded.", res.Payout.Number)
	if res.Replayed {
		msg = fmt.Sprintf("Payout %s already recorded.", res.Payout.Number)
	}
	inertia.Flash(r, "toast", msg)
	return web.Redirect(fmt.Sprintf("/p/%s/finance/owner-statements/%d/%s", prop.Code, res.Payout.UnitOwnerID, res.Payout.Month.Format("2006-01")))
}

func mapPayoutError(err error) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, actions.ErrPayoutAmountInvalid), errors.Is(err, actions.ErrPayoutExceedsOwed), errors.Is(err, actions.ErrPayoutNothingOwed):
		return web.Invalid("amount", err.Error())
	case errors.Is(err, actions.ErrPayoutPaidOnInFuture):
		return web.Invalid("paid_on", err.Error())
	case errors.Is(err, actions.ErrPayoutIdempotencyRequired), errors.Is(err, actions.ErrPayoutIdempotencyConflict):
		return web.Invalid("idempotency_key", err.Error())
	case errors.Is(err, actions.ErrPayoutStatementNotIssued), errors.Is(err, actions.ErrPayoutMethodInvalid):
		return web.Invalid("statement", err.Error())
	default:
		return web.Fail(err)
	}
}
