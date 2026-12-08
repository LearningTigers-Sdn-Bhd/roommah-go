package unitautoassigns

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	_, err = ledger.AutoAssignStayUnit(r, prop, models.CurrentUser(r), stayID)
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrDayUseAction), errors.Is(err, ledger.ErrUnitAssignmentClosed), errors.Is(err, ledger.ErrNoFreeUnit):
		return web.Invalid("unit_id", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Unit auto-assigned.")
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d", prop.Code, stayID))
}
