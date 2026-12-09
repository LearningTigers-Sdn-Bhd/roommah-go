package eventpayments

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/facilities/facilityresponses"
	"app/models"
)

type Form struct {
	PaymentMethodID *int64          `json:"payment_method_id"`
	Purpose         string          `json:"purpose"`
	Amount          numeric.Decimal `json:"amount"`
	ReceivedOn      *date.Date      `json:"received_on"`
	Reference       *string         `json:"reference"`
	Notes           *string         `json:"notes"`
	IdempotencyKey  string          `json:"idempotency_key"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required),
		rule.Field(&f.Reference, rule.Max(100)),
		rule.Field(&f.Notes, rule.Max(500)),
		rule.Field(&f.IdempotencyKey, rule.Required, rule.Max(100)),
	)
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("event")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	res, err := ledger.RecordEventPayment(r, prop, models.CurrentUser(r), id, ledger.RecordPaymentInput{
		PaymentMethodID: form.PaymentMethodID, Purpose: models.PaymentPurpose(form.Purpose),
		Amount: form.Amount, ReceivedOn: form.ReceivedOn, Reference: form.Reference,
		Notes: form.Notes, IdempotencyKey: form.IdempotencyKey,
	})
	toast := ""
	if err == nil {
		toast = fmt.Sprintf("Recorded %s %s payment (%s).", prop.Currency, res.Payment.Amount.String(), res.Payment.DocumentNumber())
	}
	return facilityresponses.Respond(r, err, facilityresponses.Base(r)+"/events/"+facilityresponses.ID(id), toast)
}
