package staystatuses

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type StatusForm struct {
	Status               models.StayStatus `json:"status"`
	CreditOverrideReason string            `json:"credit_override_reason"`
	Reason               string            `json:"reason"`
}

func (f *StatusForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required),
		rule.Field(&f.Reason, rule.Max(500)),
		rule.Field(&f.CreditOverrideReason, rule.Max(500)),
	)
}

func Store(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StatusForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	reason := form.Reason
	if form.Status == models.StayCheckedIn {
		reason = form.CreditOverrideReason
	}
	if _, err := ledger.TransitionStayStatus(r, prop, models.CurrentUser(r), stayID, form.Status, reason); err != nil {
		if errors.Is(err, ledger.ErrCreditLimitExceeded) {
			return web.Invalid("credit_override_reason", err.Error())
		}
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, ledger.ErrStayTransitionInvalid) || errors.Is(err, inventory.ErrUnitNotAvailable) || errors.Is(err, ledger.ErrDayUseDate) ||
			errors.Is(err, ledger.ErrDayUseCheckInDate) || errors.Is(err, ledger.ErrArrivalNotReached) ||
			errors.Is(err, ledger.ErrNationalityRequired) ||
			errors.Is(err, inventory.ErrDayUsePrice) || errors.Is(err, inventory.ErrDayUseWindow) {
			return web.Invalid("status", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/" + prop.Code + "/stays/" + strconv.FormatInt(stayID, 10))
}
