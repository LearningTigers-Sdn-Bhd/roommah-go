package staynoshows

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type NoShowForm struct {
	DoNotCharge  bool   `json:"do_not_charge"`
	Reason       string `json:"reason"`
	ExpectedFee  string `json:"expected_fee"`
	RemoveAddOns bool   `json:"remove_add_ons"`
}

func (f *NoShowForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Max(500)),
		rule.Field(&f.ExpectedFee, rule.Max(20)),
	)
}

func Store(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NoShowForm]()
	if err != nil {
		return web.Fail(err)
	}
	var expectedFee *numeric.Decimal
	if form.ExpectedFee != "" {
		parsed, err := numeric.Parse(form.ExpectedFee)
		if err != nil {
			return web.Invalid("expected_fee", ledger.ErrAmountInvalid.Error())
		}
		expectedFee = &parsed
	}
	prop := guards.CurrentProperty(r)
	_, err = ledger.MarkStayNoShow(r, prop, models.CurrentUser(r), stayID, ledger.StaffNoShowInput{
		DoNotCharge: form.DoNotCharge, Reason: form.Reason, ExpectedFee: expectedFee, RemoveAddOns: form.RemoveAddOns,
	})
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrStayTransitionInvalid), errors.Is(err, ledger.ErrArrivalNotReached),
		errors.Is(err, ledger.ErrReasonRequired), errors.Is(err, ledger.ErrPolicyFeeChanged),
		errors.Is(err, ledger.ErrFolioNotOpen), errors.Is(err, ledger.ErrBusinessDateClosed),
		errors.Is(err, ledger.ErrBusinessDateAuditing), errors.Is(err, access.ErrInclusiveTaxExceedsAmount):
		return web.Invalid("no_show", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Stay marked as no-show.")
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d", prop.Code, stayID))
}
