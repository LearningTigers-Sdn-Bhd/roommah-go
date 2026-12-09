package eventcityledgers

import (
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/facilities/facilityresponses"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("event")
	if err != nil {
		return web.Fail(err)
	}
	inv, err := ledger.SettleEventToCityLedger(r, guards.CurrentProperty(r), models.CurrentUser(r), id)
	return facilityresponses.Respond(r, err, facilityresponses.Base(r)+"/events/"+facilityresponses.ID(id), "Settled to City ledger ("+inv.Number+").")
}
