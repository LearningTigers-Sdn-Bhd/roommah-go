package paymentrefunds

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type StoreRefund struct {
	Amount          numeric.Decimal `json:"amount"`
	PaymentMethodID *int64          `json:"payment_method_id"`
	Reason          *string         `json:"reason"`
	Reference       *string         `json:"reference"`
	Notes           *string         `json:"notes"`
	IdempotencyKey  string          `json:"idempotency_key"`
}

func (f *StoreRefund) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required),
		rule.Field(&f.Reason, rule.Max(500)),
		rule.Field(&f.Reference, rule.Max(100)),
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

	form, err := r.Validate[StoreRefund]()
	if err != nil {
		return web.Fail(err)
	}

	res, err := ledger.RefundPayment(r, prop, models.CurrentUser(r), stayID, paymentID, ledger.RefundPaymentInput{
		Amount:           form.Amount,
		TargetMethodID:   form.PaymentMethodID,
		Reason:           form.Reason,
		Reference:        form.Reference,
		Notes:            form.Notes,
		IdempotencyKey:   form.IdempotencyKey,
		AllowOtherMethod: guards.HasPermission(r, models.PermPaymentRefundOtherMethod),
	})
	if err != nil {
		return MapError(err)
	}

	if res.PendingGatewayRefund != nil {
		inertia.Flash(r, "toast", fmt.Sprintf("Online refund of %s %s submitted to Curlec (waiting confirmation).", prop.Currency, res.PendingGatewayRefund.Amount.String()))
	} else {
		inertia.Flash(r, "toast", fmt.Sprintf("Refund %s recorded.", res.Payment.DocumentNumber()))
	}
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}

// MapError turns a refund refusal into a form error on the field it concerns.
func MapError(err error) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrAmountInvalid), errors.Is(err, ledger.ErrRefundExceedsPayment):
		return web.Invalid("amount", err.Error())
	case errors.Is(err, ledger.ErrMethodNotAvailable),
		errors.Is(err, ledger.ErrOtherMethodNotAllowed),
		errors.Is(err, ledger.ErrRefundMethodMismatch),
		errors.Is(err, ledger.ErrOnlineRefundOnly):
		return web.Invalid("payment_method_id", err.Error())
	case errors.Is(err, ledger.ErrRefundReasonRequired):
		return web.Invalid("reason", err.Error())
	case errors.Is(err, ledger.ErrNotRefundable),
		errors.Is(err, ledger.ErrFolioNotOpen),
		errors.Is(err, ledger.ErrBusinessDateClosed),
		errors.Is(err, ledger.ErrBusinessDateAuditing),
		errors.Is(err, ledger.ErrCurlecNotConfigured),
		errors.Is(err, ledger.ErrCurlecRefundFailed),
		errors.Is(err, ledger.ErrCurlecRefundUnconfirmed):
		return web.Invalid("refund", err.Error())
	default:
		return web.Fail(err)
	}
}
