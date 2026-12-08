package dayusecheckouts

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type checkoutForm struct {
	StartTime   string           `json:"start_time"`
	EndTime     string           `json:"end_time"`
	RatePlanID  *int64           `json:"rate_plan_id"`
	Amount      *numeric.Decimal `json:"amount"`
	Reason      *string          `json:"reason"`
	CollectCash bool             `json:"collect_cash"`
}

func (f *checkoutForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Max(500)))
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[checkoutForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.CollectCash && !guards.HasPermission(r, models.PermPaymentRecord) {
		return web.Abort(http.StatusForbidden)
	}
	prop := guards.CurrentProperty(r)
	_, err = ledger.CheckOutAsDayUse(r, prop, models.CurrentUser(r), id, ledger.DayUseConversionInput{
		StartTime: form.StartTime, EndTime: form.EndTime, RatePlanID: form.RatePlanID, Amount: form.Amount,
		Reason: form.Reason, CollectCash: form.CollectCash,
	})
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrDayUseEnd):
		return web.Invalid("end_time", err.Error())
	case errors.Is(err, inventory.ErrDayUseAmount), errors.Is(err, inventory.ErrDayUsePrice),
		errors.Is(err, inventory.ErrDayUseWindow), errors.Is(err, inventory.ErrDayUsePlan), errors.Is(err, inventory.ErrRatePlanMismatch):
		return web.Invalid("amount", err.Error())
	case errors.Is(err, ledger.ErrDayUseConversion), errors.Is(err, ledger.ErrDayUseAuditPending),
		errors.Is(err, ledger.ErrNightAlreadyPosted), errors.Is(err, ledger.ErrBalanceNotZero),
		errors.Is(err, inventory.ErrUnitNotAvailable):
		return web.Invalid("stay", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, id))
}
