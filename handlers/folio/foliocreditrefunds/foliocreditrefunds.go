package foliocreditrefunds

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/folio/paymentrefunds"
	"app/models"
)

type CreditRefund struct {
	Amount          numeric.Decimal `json:"amount"`
	PaymentMethodID *int64          `json:"payment_method_id"`
	Reason          *string         `json:"reason"`
	Reference       *string         `json:"reference"`
	Notes           *string         `json:"notes"`
	IdempotencyKey  string          `json:"idempotency_key"`
}

func (f *CreditRefund) Rules() validation.Rules {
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
	form, err := r.Validate[CreditRefund]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = ledger.RefundFolioCredit(r, prop, models.CurrentUser(r), stayID, ledger.RefundPaymentInput{
		Amount:           form.Amount,
		TargetMethodID:   form.PaymentMethodID,
		Reason:           form.Reason,
		Reference:        form.Reference,
		Notes:            form.Notes,
		IdempotencyKey:   form.IdempotencyKey,
		AllowOtherMethod: guards.HasPermission(r, models.PermPaymentRefundOtherMethod),
	})
	if errors.Is(err, ledger.ErrCreditNotRefundable) {
		return web.Invalid("amount", err.Error())
	}
	if err != nil {
		return paymentrefunds.MapError(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("Credit of %s %s refunded.", prop.Currency, form.Amount.Round(2).String()))
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}
