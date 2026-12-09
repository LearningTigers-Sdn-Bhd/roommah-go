// Package stayfacilities renders the Activities & facilities page for a stay.
package stayfacilities

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	stay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("id", stayID).With("guest", "unit").First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	bookings, err := ledger.OwnerFacilityBookings(r, prop, "stay_id", stay.ID)
	if err != nil {
		return web.Fail(err)
	}
	facilities, err := ledger.FacilityOptions(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	chargeTo, err := ledger.StayChargeToOptions(r, prop, stay)
	if err != nil {
		return web.Fail(err)
	}
	defaultDate := stay.ArrivalDate
	if !prop.BusinessDate.Before(stay.ArrivalDate) && !prop.BusinessDate.After(stay.DepartureDate) {
		defaultDate = prop.BusinessDate
	}
	live := stay.Status == models.StayConfirmed || stay.Status == models.StayCheckedIn
	guestName := ""
	if stay.Guest != nil {
		guestName = stay.Guest.Name
	}
	return inertia.Render("Stays/Facilities", inertia.Props{
		"stay": map[string]any{
			"id": stay.ID, "reference": stay.Reference, "guestName": guestName,
			"arrivalDate": stay.ArrivalDate.String(), "departureDate": stay.DepartureDate.String(),
			"status": stay.Status.Badge(), "live": live,
		},
		"bookings":        bookings,
		"facilities":      facilities,
		"chargeToOptions": chargeTo,
		"defaultDate":     defaultDate.String(),
		"currency":        prop.Currency,
		"canBook":         live && guards.HasPermission(r, models.PermFacilitiesBook),
		"canPost":         guards.HasPermission(r, models.PermFacilitiesBook) && guards.HasPermission(r, models.PermFolioPostCharge),
		"urls": map[string]string{
			"stay":  fmt.Sprintf("/p/%s/stays/%d", prop.Code, stay.ID),
			"folio": fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stay.ID),
			"book":  fmt.Sprintf("/p/%s/facility-bookings", prop.Code),
			"quote": fmt.Sprintf("/p/%s/facility-bookings/quote", prop.Code),
			"base":  fmt.Sprintf("/p/%s", prop.Code),
		},
	})
}
