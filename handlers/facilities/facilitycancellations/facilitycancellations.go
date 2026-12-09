package facilitycancellations

import (
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/facilities/facilitybookings"
	"app/handlers/facilities/facilityresponses"
	"app/models"
)

// Store cancels a booking, reversing its charge when it is posted.
func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("booking")
	if err != nil {
		return web.Fail(err)
	}
	b, err := ledger.CancelFacilityBooking(r, guards.CurrentProperty(r), models.CurrentUser(r), id)
	return facilityresponses.Respond(r, err, facilitybookings.OwnerPath(r, b.EventID, b.StayID), "Booking cancelled.")
}
