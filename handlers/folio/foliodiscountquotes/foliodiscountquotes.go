package foliodiscountquotes

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
)

type StoreQuote struct {
	DiscountID int64            `json:"discount_id"`
	Amount     *numeric.Decimal `json:"amount"`
}

func (f *StoreQuote) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.DiscountID, rule.Required))
}

func Store(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreQuote]()
	if err != nil {
		return web.Fail(err)
	}
	quote, err := ledger.QuoteStayDiscount(r, guards.CurrentProperty(r), stayID, form.DiscountID, form.Amount)
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrDiscountNotFound), errors.Is(err, ledger.ErrDiscountNothingEligible):
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	case err != nil:
		return web.Fail(err)
	}
	refusal := ""
	if quote.AmountRefusal != nil {
		refusal = quote.AmountRefusal.Error()
	} else if len(quote.Lines) == 0 {
		refusal = ledger.ErrDiscountNothingEligible.Error()
	}
	return web.JSON(map[string]any{"quote": quote, "refusal": refusal})
}
