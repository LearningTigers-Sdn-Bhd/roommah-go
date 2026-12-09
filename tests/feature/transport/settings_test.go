package transport_test

import (
	"fmt"
	"testing"

	"go.laravel.com/feature"

	"app/actions/access"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestTransportSettingsNeedFlagAndScope(t *testing.T) {
	f := setup(t, false)
	own := f.base + "/settings/transportation"
	f.client.Get(own).AssertInertia("Settings/Transportation").AssertProp("tab", "routes")
	other := setup(t, false)
	route := other.route(t, models.TransportRoad, nil, nil)
	f.client.Get(fmt.Sprintf("%s/routes/%d", own, route.ID)).AssertNotFound()
	f.client.Get(fmt.Sprintf("%s/stays/%d/transport", f.base, other.stay.ID)).AssertNotFound()
	must(t, feature.For(&f.Prop).Deactivate(f.client.Context(), features.Boats))
	f.client.Get(f.base + "/boats").AssertNotFound()
	f.client.PostJSON(f.base+"/boats/manifest", map[string]string{"date": f.stay.ArrivalDate.String()}).AssertNotFound()
	f.client.PutJSON(f.stayURL+"/transport/boat/in", map[string]string{"charge_type": "own", "time": "10:00"}).AssertNotFound()
	f.client.Get(f.stayURL+"/transport").AssertInertia("Stays/Transport").AssertProp("slots.0.mode", "road")
	must(t, feature.For(&f.Prop).Deactivate(f.client.Context(), features.LandTransfers))
	f.client.Get(own).AssertNotFound()
	f.client.Get(f.stayURL + "/transport").AssertNotFound()
}

func TestTransportRoutesAndFaresRejectUnavailableSettings(t *testing.T) {
	f := setup(t, false)
	fare := f.fare(t, "Speedboat", "BOAT", "35.00", true)
	route := f.route(t, models.TransportBoat, &fare.ID, nil)
	base := f.base + "/settings/transportation"
	f.client.PostJSON(base+"/fares", map[string]any{"name": "speedboat", "code": "SPEED_ALT",
		"price": "35.00", "per_guest": true}).AssertInvalid("name")
	f.client.PutJSON(fmt.Sprintf("%s/fares/%d", base, fare.ID), map[string]any{"name": "Speedboat", "code": "BOAT",
		"price": "35.00", "per_guest": true, "active": false}).AssertInvalid("active")
	addOns := fmt.Sprintf("%s/settings/charge-items/%d/add-ons", f.base, fare.ID)
	f.client.PutJSON(addOns, map[string]bool{"auto_add": true}).AssertInvalid("auto_add")
	f.client.PutJSON(fmt.Sprintf("%s/settings/charge-items/%d", f.base, fare.ID), map[string]any{
		"name": "Speedboat", "code": "BOAT", "default_amount": "35.00", "charging_unit": "per_guest", "active": false,
	}).AssertInvalid("active")
	f.client.PostJSON(base+"/routes", map[string]string{"mode": "boat", "name": "BOAT ROUTE", "place": "Jetty"}).AssertInvalid("name")
	detail := fmt.Sprintf("%s/routes/%d", base, route.ID)
	f.client.PostJSON(detail+"/departures", map[string]string{"direction": "in", "leaves_at": "10:00", "arrives_at": "09:15"}).
		AssertInvalid("arrives_at")
	dep := f.departure(t, route.ID, models.DirectionIn, "09:00", "09:45", nil)
	f.client.Get(detail).AssertInertia("Settings/TransportRoute").AssertProp("departures.0.leaves_at", "09:00")
	f.boatLeg(dep)
	f.client.DeleteJSON(fmt.Sprintf("%s/departures/%d", detail, dep.ID), nil).AssertInvalid("departure")
}

func TestTransportViewerCanDownloadAndCannotManage(t *testing.T) {
	f := setup(t, false)
	route := f.route(t, models.TransportRoad, nil, nil)
	f.client.PutJSON(f.stayURL+"/transport/road/in", map[string]any{"route_id": route.ID, "charge_type": "included", "time": "10:30"}).
		AssertRedirect(f.stayURL + "/transport")
	role, err := access.CreateCustomRole(f.client.Context(), &f.Prop, &f.User, true, "Transport Viewer",
		[]models.Permission{models.PermReservationsView})
	must(t, err)
	viewer := f.client.Create(factories.User)
	tests.TrustBrowser(t, f.client, viewer)
	fixtures.AttachMembership(t, f.client, f.Prop, viewer, role)
	client := f.client.ActingAs(&viewer)
	client.Get(f.base + "/settings/transportation").AssertForbidden()
	client.PutJSON(f.stayURL+"/transport/road/in", map[string]any{}).AssertForbidden()
	client.Get(f.base+"/transfers").AssertInertia("Operations/Transfers").AssertProp("board.legs.0.guest", "")
	client.PostJSON(f.base+"/transfers/manifest", map[string]any{"date": f.stay.ArrivalDate.String(), "format": "csv"}).
		AssertOK().AssertDontSee("Aisyah Wong")
}
