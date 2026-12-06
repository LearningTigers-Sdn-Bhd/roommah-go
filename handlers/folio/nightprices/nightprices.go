package nightprices

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type ChangePriceForm struct {
	NightIDs []int64         `json:"night_ids"`
	Price    numeric.Decimal `json:"price"`
	Reason   string          `json:"reason"`
}

func (f *ChangePriceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Max(500)),
	)
}

func Store(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ChangePriceForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	_, err = ledger.ChangeNightPrice(r, prop, models.CurrentUser(r), stayID, form.NightIDs, form.Price, form.Reason)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		switch {
		case errors.Is(err, ledger.ErrNightPriceAmountInvalid), errors.Is(err, ledger.ErrFreeStayPrice):
			return web.Invalid("price", err.Error())
		case errors.Is(err, ledger.ErrNightPriceReasonMissing):
			return web.Invalid("reason", err.Error())
		case errors.Is(err, ledger.ErrNightPriceInvalidStatus),
			errors.Is(err, ledger.ErrNightPriceNightsInvalid),
			errors.Is(err, ledger.ErrFolioNotOpen):
			return web.Invalid("night_ids", err.Error())
		default:
			return web.Fail(err)
		}
	}

	return web.Redirect("/p/"+prop.Code+"/stays/"+strconv.FormatInt(stayID, 10)).With("status", "Night price updated.")
}
