package staygroupunits

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/stays/staygroups"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	groupID, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[staygroups.UnitForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	_, err = ledger.AddStayGroupUnit(r, prop, models.CurrentUser(r), groupID, form.Input(r))
	if errors.Is(err, ledger.ErrGroupNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, ledger.ErrGroupClosed) || errors.Is(err, ledger.ErrGroupAddOneLine) {
		return web.Invalid("units", err.Error())
	}
	if err != nil {
		return web.Invalid("units", "This unit could not be booked. Check the dates, guests and rate plan.")
	}
	return web.Redirect(fmt.Sprintf("/p/%s/stay-groups/%d", prop.Code, groupID))
}
