package arpayments

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/cityledger"
	"app/models"
)

type paymentForm struct {
	PaymentMethodID int64  `json:"payment_method_id"`
	Amount          string `json:"amount"`
	ReceivedOn      string `json:"received_on"`
	Reference       string `json:"reference"`
	Notes           string `json:"notes"`
	IdempotencyKey  string `json:"idempotency_key"`
	Allocate        bool   `json:"allocate"`
}

func (f *paymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PaymentMethodID, rule.Required),
		rule.Field(&f.Amount, rule.Required, rule.Max(40)),
		rule.Field(&f.IdempotencyKey, rule.Required, rule.Max(120)),
		rule.Field(&f.Reference, rule.Max(100)),
	)
}

func Store(r *web.Request) *web.Response {
	company, err := r.PathInt("company")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[paymentForm]()
	if err != nil {
		return web.Fail(err)
	}
	var receivedOn date.Date
	if form.ReceivedOn != "" {
		receivedOn, err = date.Parse(form.ReceivedOn)
		if err != nil {
			return web.Invalid("received_on", "Enter a valid received date.")
		}
	}
	prop := guards.CurrentProperty(r)
	result, err := ledger.RecordArPayment(r, prop, models.CurrentUser(r), company, ledger.ArPaymentInput{
		PaymentMethodID: form.PaymentMethodID, Amount: form.Amount, ReceivedOn: receivedOn,
		Reference: form.Reference, Notes: form.Notes, IdempotencyKey: form.IdempotencyKey, Allocate: form.Allocate,
	})
	if err != nil {
		return cityledger.RespondPaymentError("payment", err)
	}
	message := "Payment recorded."
	if result.Replayed {
		message = "This payment was already recorded."
	}
	if result.Payment.ReceiptNumber != nil {
		message = fmt.Sprintf("Payment %s recorded.", *result.Payment.ReceiptNumber)
		if result.Replayed {
			message = fmt.Sprintf("Payment %s was already recorded.", *result.Payment.ReceiptNumber)
		}
	}
	inertia.Flash(r, "toast", message)
	return web.Redirect(cityledger.PaymentsURL(prop.Code, company))
}
