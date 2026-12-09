package nightcharges

import (
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type StoreNightCharge struct {
	Date *date.Date `json:"date"`
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Bind[StoreNightCharge]()
	if err != nil {
		return web.Fail(err)
	}

	res, err := ledger.PostNightCharge(r, prop, models.CurrentUser(r), stayID, form.Date)
	if err != nil {
		switch {
		case errors.Is(err, ledger.ErrStayNotPostable),
			errors.Is(err, ledger.ErrNightNotFound),
			errors.Is(err, ledger.ErrNightAfterBusinessDate),
			errors.Is(err, ledger.ErrFolioNotOpen),
			errors.Is(err, ledger.ErrFolioSettledToCityLedger),
			errors.Is(err, ledger.ErrNationalityRequired),
			errors.Is(err, ledger.ErrBusinessDateClosed),
			errors.Is(err, ledger.ErrBusinessDateAuditing):
			return web.Invalid("night_charge", err.Error())
		default:
			return web.Fail(err)
		}
	}

	msg := fmt.Sprintf("Posted nightly charge on folio %s.", res.Folio.Number)
	if res.Replayed {
		msg = "Nightly charge was already posted."
	}
	inertia.Flash(r, "toast", msg)
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID))
}
