package payments

import (
	"errors"
	"fmt"
	"net/http"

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

type StorePayment struct {
	PaymentMethodID *int64          `json:"payment_method_id"`
	Purpose         string          `json:"purpose"`
	Amount          numeric.Decimal `json:"amount"`
	ReceivedOn      *date.Date      `json:"received_on"`
	Reference       *string         `json:"reference"`
	Notes           *string         `json:"notes"`
	IdempotencyKey  string          `json:"idempotency_key"`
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

	res, err := actions.RecordPayment(r, prop, models.CurrentUser(r), stayID, actions.RecordPaymentInput{
		PaymentMethodID: form.PaymentMethodID,
		Purpose:         models.PaymentPurpose(form.Purpose),
		Amount:          form.Amount,
		ReceivedOn:      form.ReceivedOn,
		Reference:       form.Reference,
		Notes:           form.Notes,
		IdempotencyKey:  form.IdempotencyKey,
	})
	if err != nil {
		return mapPaymentError(err)
	}

	msg := fmt.Sprintf("Recorded %s %s payment (%s).", prop.Currency, res.Payment.Amount.String(), res.Payment.DocumentNumber())
	if res.Replayed {
		msg = fmt.Sprintf("Payment %s was already recorded.", res.Payment.DocumentNumber())
	}
	inertia.Flash(r, "toast", msg)
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}

func mapPaymentError(err error) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, actions.ErrAmountInvalid):
		return web.Invalid("amount", err.Error())
	case errors.Is(err, actions.ErrReceivedOnInFuture):
		return web.Invalid("received_on", err.Error())
	case errors.Is(err, actions.ErrPurposeInvalid):
		return web.Invalid("purpose", err.Error())
	case errors.Is(err, actions.ErrMethodNotAvailable):
		return web.Invalid("payment_method_id", err.Error())
	case errors.Is(err, actions.ErrReferenceRequired):
		return web.Invalid("reference", err.Error())
	case errors.Is(err, actions.ErrFolioNotOpen),
		errors.Is(err, actions.ErrBusinessDateClosed),
		errors.Is(err, actions.ErrBusinessDateAuditing):
		return web.Invalid("payment", err.Error())
	default:
		return web.Fail(err)
	}
}
