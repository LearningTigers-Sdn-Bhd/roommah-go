package eventreversals

import (
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/facilities/facilityresponses"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	eventID, err := r.PathInt("event")
	if err != nil {
		return web.Fail(err)
	}
	lineID, err := r.PathInt("line")
	if err != nil {
		return web.Fail(err)
	}
	_, err = ledger.ReverseEventLine(r, guards.CurrentProperty(r), models.CurrentUser(r), eventID, lineID)
	return facilityresponses.Respond(r, err, facilityresponses.Base(r)+"/events/"+facilityresponses.ID(eventID), "Charge reversed.")
}
