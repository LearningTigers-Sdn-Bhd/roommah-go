package eventcharges

import (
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
	ChargeItemID   *int64          `json:"charge_item_id"`
	Description    string          `json:"description"`
	Quantity       int             `json:"quantity"`
	UnitAmount     numeric.Decimal `json:"unit_amount"`
	ServiceDate    *date.Date      `json:"service_date"`
	IdempotencyKey string          `json:"idempotency_key"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Description, rule.Max(200)),
		rule.Field(&f.Quantity, rule.Required),
		rule.Field(&f.UnitAmount, rule.Required),
		rule.Field(&f.IdempotencyKey, rule.Max(100)),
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
	_, err = ledger.PostEventCharge(r, guards.CurrentProperty(r), models.CurrentUser(r), id, ledger.ManualChargeInput{
		ChargeItemID: form.ChargeItemID, Description: form.Description, Quantity: form.Quantity,
		UnitAmount: form.UnitAmount, ServiceDate: form.ServiceDate, IdempotencyKey: form.IdempotencyKey,
	})
	return facilityresponses.Respond(r, err, facilityresponses.Base(r)+"/events/"+facilityresponses.ID(id), "Charge posted.")
}
