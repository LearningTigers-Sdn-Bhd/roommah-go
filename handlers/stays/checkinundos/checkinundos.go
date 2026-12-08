package checkinundos

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type UndoCheckInForm struct {
	Reason string `json:"reason"`
}

func (f *UndoCheckInForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Max(500)))
}

func Store(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UndoCheckInForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	_, err = ledger.UndoCheckIn(r, prop, models.CurrentUser(r), stayID, form.Reason)
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrDayUseAction), errors.Is(err, ledger.ErrStayTransitionInvalid), errors.Is(err, ledger.ErrReasonRequired),
		errors.Is(err, ledger.ErrUndoCheckInTooLate), errors.Is(err, ledger.ErrNightAlreadyPosted),
		errors.Is(err, ledger.ErrBusinessDateClosed), errors.Is(err, ledger.ErrBusinessDateAuditing):
		return web.Invalid("undo_check_in", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Check-in undone.")
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d", prop.Code, stayID))
}
