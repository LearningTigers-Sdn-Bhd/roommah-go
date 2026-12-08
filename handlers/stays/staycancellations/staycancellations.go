package staycancellations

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

type CancelStayForm struct {
	DoNotCharge    bool   `json:"do_not_charge"`
	Reason         string `json:"reason"`
	ExpectedFee    string `json:"expected_fee"`
	RemoveAddOns   bool   `json:"remove_add_ons"`
	RefundCredit   bool   `json:"refund_credit"`
	IdempotencyKey string `json:"idempotency_key"`
}

func (f *CancelStayForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Max(500)),
		rule.Field(&f.ExpectedFee, rule.Max(20)),
		rule.Field(&f.IdempotencyKey, rule.Max(80)),
	)
}

func Store(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[CancelStayForm]()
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
	canRefund := form.RefundCredit && guards.HasPermission(r, models.PermPaymentRefund)
	result, err := ledger.CancelStay(r, prop, models.CurrentUser(r), stayID, ledger.StaffCancelInput{
		DoNotCharge: form.DoNotCharge, Reason: form.Reason, ExpectedFee: expectedFee,
		RemoveAddOns: form.RemoveAddOns, RefundCredit: canRefund, IdempotencyKey: form.IdempotencyKey,
	})
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrStayTransitionInvalid), errors.Is(err, ledger.ErrReasonRequired),
		errors.Is(err, ledger.ErrPolicyFeeChanged), errors.Is(err, ledger.ErrFolioNotOpen),
		errors.Is(err, ledger.ErrBusinessDateClosed), errors.Is(err, ledger.ErrBusinessDateAuditing),
		errors.Is(err, ledger.ErrCreditNotRefundable), errors.Is(err, ledger.ErrCurlecNotConfigured),
		errors.Is(err, access.ErrInclusiveTaxExceedsAmount):
		return web.Invalid("cancel", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	if result.Refunded.Sign() > 0 {
		inertia.Flash(r, "toast", fmt.Sprintf("Stay cancelled and %s %s refunded.", prop.Currency, result.Refunded.Round(2)))
	} else {
		inertia.Flash(r, "toast", "Stay cancelled.")
	}
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d", prop.Code, stayID))
}
