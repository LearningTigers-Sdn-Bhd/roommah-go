package facilityorders

import (
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/facilities/facilityresponses"
	"app/handlers/facilities/facilitysettings"
	"app/models"
)

type Form struct {
	IDs []int64 `json:"ids"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	kind := facilitysettings.Kind(r)
	err = ledger.ReorderFacilities(r, guards.CurrentProperty(r), models.CurrentUser(r), kind, form.IDs)
	return facilityresponses.Respond(r, err, facilitysettings.Path(r, kind), "")
}
