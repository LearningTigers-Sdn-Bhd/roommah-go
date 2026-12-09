package transport_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/ledger"
	"app/features"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

type transportFixture struct {
	fixtures.StayFixture
	client  *laraveltest.Client
	base    string
	stay    models.Stay
	stayURL string
}

func setup(t *testing.T, child bool) transportFixture {
	t.Helper()
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	f.Prop.BusinessDate = date.Date{Year: 2026, Month: 10, Day: 10}
	must(t, model.Save(client.Context(), &f.Prop))
	must(t, feature.For(&f.Prop).Activate(client.Context(), features.Boats))
	must(t, feature.For(&f.Prop).Activate(client.Context(), features.LandTransfers))
	var ages []int
	if child {
		must(t, core.SeedPropertyAgeGroups(client.Context(), f.Prop.ID))
		ages = []int{6}
	}
	stay, err := ledger.CreateStay(client.Context(), &f.Prop, &f.User, ledger.CreateStayInput{
		UnitTypeID: f.UnitType.ID, UnitID: &f.UnitA.ID, RatePlanID: f.Plan.ID, ArrivalDate: f.Prop.BusinessDate,
		DepartureDate: f.Prop.BusinessDate.AddDays(2), Adults: 2, Children: len(ages), ChildAges: ages, GuestName: "Aisyah Wong",
	})
	must(t, err)
	base := "/p/" + f.Prop.Code
	return transportFixture{f, client.ActingAs(&f.User), base, stay, fmt.Sprintf("%s/stays/%d", base, stay.ID)}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (f transportFixture) fare(t *testing.T, name, code, price string, perGuest bool) models.ChargeItem {
	t.Helper()
	url := f.base + "/settings/transportation/fares"
	f.client.PostJSON(url, map[string]any{"name": name, "code": code, "price": price, "per_guest": perGuest}).AssertRedirect(url)
	item, err := model.Query[models.ChargeItem]().WhereEq("property_id", f.Prop.ID).WhereEq("name", name).First(f.client.Context())
	must(t, err)
	return item
}

func (f transportFixture) route(t *testing.T, mode models.TransportMode, person, private *int64) models.TransportRoute {
	t.Helper()
	url := f.base + "/settings/transportation/routes"
	f.client.PostJSON(url, map[string]any{"mode": mode, "name": string(mode) + " route", "place": "Kuala Besut jetty",
		"minutes": 45, "seats": 20, "per_person_charge_item_id": person, "private_charge_item_id": private}).AssertRedirectContains(url + "/")
	route, err := model.Query[models.TransportRoute]().WhereEq("property_id", f.Prop.ID).WhereEq("mode", mode).First(f.client.Context())
	must(t, err)
	return route
}

func (f transportFixture) departure(t *testing.T, routeID int64, direction models.TransportDirection, leaves, arrives string, fare *int64) models.TransportDeparture {
	t.Helper()
	url := fmt.Sprintf("%s/settings/transportation/routes/%d", f.base, routeID)
	f.client.PostJSON(url+"/departures", map[string]any{"direction": direction, "leaves_at": leaves,
		"arrives_at": arrives, "charge_item_id": fare}).AssertRedirect(url)
	dep, err := model.Query[models.TransportDeparture]().WhereEq("property_id", f.Prop.ID).WhereEq("route_id", routeID).
		WhereEq("leaves_at", leaves).WhereEq("direction", direction).First(f.client.Context())
	must(t, err)
	return dep
}

func (f transportFixture) boatLeg(departure models.TransportDeparture) {
	f.client.PutJSON(f.stayURL+"/transport/boat/"+string(departure.Direction),
		map[string]any{"charge_type": "per_person", "departure_id": departure.ID}).AssertRedirect(f.stayURL + "/transport")
}

func (f transportFixture) addOns(t *testing.T) []models.StayAddOn {
	t.Helper()
	rows, err := model.Query[models.StayAddOn]().WhereEq("stay_id", f.stay.ID).OrderBy("id").Get(f.client.Context())
	must(t, err)
	return rows
}

func (f transportFixture) leg(t *testing.T, mode models.TransportMode) models.StayTransportLeg {
	t.Helper()
	row, err := model.Query[models.StayTransportLeg]().WhereEq("property_id", f.Prop.ID).
		WhereEq("stay_id", f.stay.ID).WhereEq("mode", mode).First(f.client.Context())
	must(t, err)
	return row
}

func (f transportFixture) childFare(t *testing.T) models.ChargeItem {
	t.Helper()
	fare := f.fare(t, "Speedboat", "SPEED", "35.00", true)
	groups, err := core.PropertyAgeGroups(f.client.Context(), f.Prop.ID)
	must(t, err)
	url := fmt.Sprintf("%s/settings/charge-items/%d/add-ons", f.base, fare.ID)
	f.client.PutJSON(url, map[string]any{"prices": []map[string]any{
		{"age_group_id": groups[0].ID, "pricing": "free"},
		{"age_group_id": groups[1].ID, "pricing": "percent", "value": "50.00"},
	}}).AssertRedirect(url)
	return fare
}

func (f transportFixture) assertLinks(t *testing.T, legID int64, count int) {
	t.Helper()
	found, err := db.SelectOne[int](f.client.Context(), "select count(*) from stay_transport_leg_add_ons where leg_id = ?", legID)
	must(t, err)
	if found != count {
		t.Fatalf("leg %d has %d add-on links, want %d", legID, found, count)
	}
}
