package foliodiscounts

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

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type StoreDiscount struct {
	DiscountID  int64            `json:"discount_id"`
	Amount      *numeric.Decimal `json:"amount"`
	Fingerprint string           `json:"fingerprint"`
}

func (f *StoreDiscount) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DiscountID, rule.Required),
		rule.Field(&f.Fingerprint, rule.Required, rule.Max(64)),
	)
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreDiscount]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = ledger.ApplyFolioDiscount(r, prop, models.CurrentUser(r), stayID, ledger.ApplyDiscountInput{
		DiscountID: form.DiscountID, Amount: form.Amount, Fingerprint: form.Fingerprint,
		CanSetAmounts: guards.HasPermission(r, models.PermFolioDiscountOpen),
	})
	if resp := respond(err); resp != nil {
		return resp
	}
	inertia.Flash(r, "toast", "Discount applied.")
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}

func respond(err error) *web.Response {
	switch {
	case err == nil:
		return nil
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrDiscountNotFound), errors.Is(err, ledger.ErrDiscountNothingEligible),
		errors.Is(err, ledger.ErrDiscountAmountRequired), errors.Is(err, ledger.ErrDiscountAmountInvalid),
		errors.Is(err, ledger.ErrDiscountOverride), errors.Is(err, ledger.ErrDiscountQuoteChanged),
		errors.Is(err, ledger.ErrDiscountNeedsOpenPermission), errors.Is(err, ledger.ErrFolioNotOpen),
		errors.Is(err, ledger.ErrBusinessDateClosed), errors.Is(err, ledger.ErrBusinessDateAuditing):
		return web.Invalid("discount", err.Error())
	default:
		return web.Fail(err)
	}
}
