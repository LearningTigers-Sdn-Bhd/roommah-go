package groupfoliorefunds

import (
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/folio/groupfolios"
	"app/models"
)

type refundForm struct {
	Amount         numeric.Decimal `json:"amount"`
	Reason         *string         `json:"reason"`
	IdempotencyKey string          `json:"idempotency_key"`
}

func (f *refundForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Amount, rule.Required), rule.Field(&f.IdempotencyKey, rule.Required, rule.Max(100)),
		rule.Field(&f.Reason, rule.Max(500)))
}

func Store(r *web.Request) *web.Response {
	groupID, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	folioID, err := r.PathInt("folio")
	if err != nil {
		return web.Fail(err)
	}
	paymentID, err := r.PathInt("payment")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[refundForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	_, err = ledger.RefundGroupPayment(r, prop, models.CurrentUser(r), groupID, folioID, paymentID, ledger.RefundPaymentInput{
		Amount: form.Amount, Notes: form.Reason, IdempotencyKey: form.IdempotencyKey,
	})
	return groupfolios.Respond(r, groupID, err)
}
