package groupfoliopayments

import (
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/folio/groupfolios"
	"app/handlers/folio/payments"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	groupID, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	folioID, err := r.PathInt("folio")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[payments.StorePayment]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	_, err = ledger.RecordGroupPayment(r, prop, models.CurrentUser(r), groupID, folioID, ledger.RecordPaymentInput{
		PaymentMethodID: form.PaymentMethodID, Purpose: models.PaymentPurpose(form.Purpose), Amount: form.Amount,
		ReceivedOn: form.ReceivedOn, Reference: form.Reference, Notes: form.Notes, IdempotencyKey: form.IdempotencyKey,
	})
	return groupfolios.Respond(r, groupID, err)
}
