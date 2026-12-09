package facilities_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/ledger"
	"app/models"
	"app/tests/fixtures"
)

func TestFacilityArchiveKeepsBookedHistoryAndTurnsOffChargeItem(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	hall := w.hall()
	event := w.weddingOn20Oct()
	booking := w.mustBookEvent(event, input(hall))
	base := "/p/" + w.prop.Code
	url := base + "/settings/facilities"
	endpoint := url + "/" + itoa(hall.ID)
	cleaner := fixtures.CreateStaffWithRole(t, w.client, *w.prop, models.RoleCleaning)
	w.client.ActingAs(&cleaner).DeleteJSON(endpoint, nil).AssertForbidden()
	w.client.ActingAs(w.owner).DeleteJSON(base+"/settings/activities/"+itoa(hall.ID), nil).AssertNotFound()
	w.client.ActingAs(w.owner).DeleteJSON(endpoint, nil).AssertInvalid("facility")
	w.prop.BusinessDate = booking.BookingDate.AddDays(1)
	if err := model.Save(ctx, w.prop); err != nil {
		t.Fatal(err)
	}

	w.client.ActingAs(w.owner).DeleteJSON(endpoint, nil).AssertRedirect(url)
	w.client.ActingAs(w.owner).Get(endpoint).AssertNotFound()
	w.client.ActingAs(w.owner).Get(url).AssertInertia("Settings/Facilities/Index").AssertDontSee(hall.Name)
	w.client.ActingAs(w.owner).Get(base + "/events/" + itoa(event.ID)).AssertInertia("Events/Show").AssertSee(hall.Name)
	w.client.AssertDatabaseHas("facility_bookings", db.Values{"id": booking.ID, "facility_id": hall.ID})
	w.client.AssertDatabaseHas("charge_items", db.Values{"id": hall.ChargeItemID, "active": false})
	w.client.AssertDatabaseHas("activity_logs", db.Values{"subject_id": hall.ID, "event": "facility.archived"})
	options, err := ledger.FacilityOptions(ctx, w.prop.ID)
	if err != nil || len(options) != 0 {
		t.Fatalf("archived facility in options: %+v, %v", options, err)
	}
}
