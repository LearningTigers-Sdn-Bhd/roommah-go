package facilitypostings

import (
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/facilities/facilitybookings"
	"app/handlers/facilities/facilityresponses"
	"app/models"
)

// Store posts a booking now (Post now).
func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("booking")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	b, err := ledger.FindFacilityBooking(r, prop.ID, id)
	if err != nil {
		return facilityresponses.Respond(r, err, "", "")
	}
	_, err = ledger.PostFacilityBooking(r, prop, models.CurrentUser(r), id)
	return facilityresponses.Respond(r, err, facilitybookings.OwnerPath(r, b.EventID, b.StayID), "Charge posted to the folio.")
}
