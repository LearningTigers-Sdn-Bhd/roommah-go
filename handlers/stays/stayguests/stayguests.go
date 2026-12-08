package stayguests

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type StayGuestsForm struct {
	PrimaryGuestID int64   `json:"primary_guest_id"`
	GuestIDs       []int64 `json:"guest_ids"`
}

func (f *StayGuestsForm) Rules() validation.Rules {
	return validation.For(f)
}

func Update(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StayGuestsForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if _, err := ledger.ChangeStayGuests(r, prop, models.CurrentUser(r), stayID, form.PrimaryGuestID, form.GuestIDs); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, ledger.ErrStayGuestsEmpty) || errors.Is(err, ledger.ErrBedUnitFull) {
			return web.Invalid("guest_ids", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/" + prop.Code + "/stays/" + strconv.FormatInt(stayID, 10))
}
