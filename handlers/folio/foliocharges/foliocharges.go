package foliocharges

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

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type StoreCharge struct {
	ChargeItemID   *int64          `json:"charge_item_id"`
	Description    string          `json:"description"`
	Quantity       int             `json:"quantity"`
	UnitAmount     numeric.Decimal `json:"unit_amount"`
	ServiceDate    *date.Date      `json:"service_date"`
	IdempotencyKey string          `json:"idempotency_key"`
}

func (f *StoreCharge) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Description, rule.Max(200)),
		rule.Field(&f.Quantity, rule.Required),
		rule.Field(&f.UnitAmount, rule.Required),
		rule.Field(&f.IdempotencyKey, rule.Max(100)),
	)
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreCharge]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = ledger.PostManualCharge(r, prop, models.CurrentUser(r), stayID, ledger.ManualChargeInput{
		ChargeItemID:   form.ChargeItemID,
		Description:    form.Description,
		Quantity:       form.Quantity,
		UnitAmount:     form.UnitAmount,
		ServiceDate:    form.ServiceDate,
		IdempotencyKey: form.IdempotencyKey,
	})
	if err != nil {
		return mapChargeError(err)
	}

	inertia.Flash(r, "toast", "Charge posted.")
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}

func mapChargeError(err error) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrStayNotPostable),
		errors.Is(err, ledger.ErrFolioNotOpen),
		errors.Is(err, ledger.ErrFolioSettledToCityLedger),
		errors.Is(err, ledger.ErrChargeNotFound),
		errors.Is(err, ledger.ErrChargeQuantityInvalid),
		errors.Is(err, ledger.ErrChargeAmountInvalid),
		errors.Is(err, ledger.ErrChargeOverrideNotAllowed),
		errors.Is(err, ledger.ErrChargeServiceDateInvalid),
		errors.Is(err, ledger.ErrChargeIdempotencyMismatch),
		errors.Is(err, ledger.ErrNationalityRequired),
		errors.Is(err, ledger.ErrBusinessDateClosed),
		errors.Is(err, ledger.ErrBusinessDateAuditing):
		return web.Invalid("charge", err.Error())
	default:
		return web.Fail(err)
	}
}
