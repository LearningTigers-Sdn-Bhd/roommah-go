package grouptaxwaivers

import (
	"fmt"

	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/stays/staytaxwaivers"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	groupID, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[staytaxwaivers.WaiverForm]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = ledger.WaiveGroupTax(r, prop, models.CurrentUser(r), groupID, form.StayIDs, form.Input())
	return staytaxwaivers.Respond(r, fmt.Sprintf("/p/%s/stay-groups/%d/folios", prop.Code, groupID), err, "Taxes waived.")
}
