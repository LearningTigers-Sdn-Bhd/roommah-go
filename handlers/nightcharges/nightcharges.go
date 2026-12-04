package nightcharges

import (
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type StoreNightCharge struct {
	Date *date.Date `json:"date"`
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Bind[StoreNightCharge]()
	if err != nil {
		return web.Fail(err)
	}

	res, err := actions.PostNightCharge(r, prop, models.CurrentUser(r), stayID, form.Date)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrStayNotPostable),
			errors.Is(err, actions.ErrNightNotFound),
			errors.Is(err, actions.ErrNightAfterBusinessDate),
			errors.Is(err, actions.ErrFolioNotOpen),
			errors.Is(err, actions.ErrBusinessDateClosed),
			errors.Is(err, actions.ErrBusinessDateAuditing):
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
