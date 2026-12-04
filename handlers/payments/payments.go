package payments

import (
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type StorePayment struct {
	Purpose        string          `json:"purpose"`
	Amount         numeric.Decimal `json:"amount"`
	ReceivedOn     *date.Date      `json:"received_on"`
	Reference      *string         `json:"reference"`
	Notes          *string         `json:"notes"`
	IdempotencyKey string          `json:"idempotency_key"`
}

func (f *StorePayment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Purpose, rule.Required),
		rule.Field(&f.Amount, rule.Required),
		rule.Field(&f.Reference, rule.Max(100)),
		rule.Field(&f.Notes, rule.Max(500)),
		rule.Field(&f.IdempotencyKey, rule.Required, rule.Max(100)),
	)
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StorePayment]()
	if err != nil {
		return web.Fail(err)
	}

	res, err := actions.RecordCashPayment(r, prop, models.CurrentUser(r), stayID, actions.RecordPaymentInput{
		Purpose:        models.PaymentPurpose(form.Purpose),
		Amount:         form.Amount,
		ReceivedOn:     form.ReceivedOn,
		Reference:      form.Reference,
		Notes:          form.Notes,
		IdempotencyKey: form.IdempotencyKey,
	})
	if err != nil {
		return mapPaymentError(err)
	}

	msg := fmt.Sprintf("Recorded %s %s cash payment (%s).", prop.Currency, res.Payment.Amount.String(), res.Payment.ReceiptNumber)
	inertia.Flash(r, "toast", msg)
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}

func mapPaymentError(err error) *web.Response {
	switch {
	case errors.Is(err, actions.ErrAmountInvalid):
		return web.Invalid("amount", err.Error())
	case errors.Is(err, actions.ErrReceivedOnInFuture):
		return web.Invalid("received_on", err.Error())
	case errors.Is(err, actions.ErrPurposeInvalid):
		return web.Invalid("purpose", err.Error())
	case errors.Is(err, actions.ErrFolioNotOpen):
		return web.Invalid("payment", err.Error())
	default:
		return web.Fail(err)
	}
}
