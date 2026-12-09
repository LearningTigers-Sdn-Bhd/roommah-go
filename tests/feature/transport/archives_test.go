package transport_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests/fixtures"
)

func TestTransportRouteArchiveRefusesOpenTripsAndKeepsHistory(t *testing.T) {
	f := setup(t, false)
	ctx := f.client.Context()
	route := f.route(t, models.TransportRoad, nil, nil)
	base := f.base + "/settings/transportation/routes"
	target := fmt.Sprintf("%s/%d", base, route.ID)
	trip := map[string]any{"route_id": route.ID, "charge_type": "included", "time": "10:00"}
	f.client.PutJSON(f.stayURL+"/transport/road/in", trip).AssertRedirect(f.stayURL + "/transport")
	f.client.DeleteJSON(target, nil).AssertInvalid("archive")

	foreign := f.client.Create(factories.Property)
	foreignRoute, err := db.SelectOne[int64](ctx, "insert into transport_routes(property_id, mode, name, place) values (?, 'road', 'Foreign', 'Jetty') returning id", foreign.ID)
	must(t, err)
	f.client.DeleteJSON(fmt.Sprintf("%s/%d", base, foreignRoute), nil).AssertNotFound()
	cleaner := fixtures.CreateStaffWithRole(t, f.client, f.Prop, models.RoleCleaning)
	f.client.ActingAs(&cleaner).DeleteJSON(target, nil).AssertForbidden()
	_, err = db.Exec(ctx, "update stays set status = 'checked_out' where id = ?", f.stay.ID)
	must(t, err)
	f.client.ActingAs(&f.User).DeleteJSON(target, nil).AssertRedirect(base)
	f.client.Get(target).AssertNotFound()
	f.client.Get(base).AssertInertia("Settings/Transportation").AssertDontSee(route.Name)
	f.client.Get(f.stayURL+"/transport").AssertInertia("Stays/Transport").AssertProp("slots.2.route_name", route.Name)
	f.client.PostJSON(base, map[string]string{"name": route.Name, "mode": "road", "place": route.Place}).AssertRedirectContains(base + "/")
}

func TestTransportFleetArchiveRejectsUpcomingRunsAndRetainsPastManifest(t *testing.T) {
	f := setup(t, false)
	ctx := f.client.Context()
	base := f.base + "/settings/transportation"
	f.client.PostJSON(base+"/vehicles", map[string]any{"name": "Island Van", "mode": "road", "seats": 8}).AssertRedirect(base + "/vehicles")
	f.client.PostJSON(base+"/crew", map[string]string{"name": "Driver Ali"}).AssertRedirect(base + "/crew")
	v, err := model.Query[models.TransportVehicle]().WhereEq("property_id", f.Prop.ID).First(ctx)
	must(t, err)
	c, err := model.Query[models.TransportCrewMember]().WhereEq("property_id", f.Prop.ID).First(ctx)
	must(t, err)
	van, crew := fmt.Sprintf("%s/vehicles/%d", base, v.ID), fmt.Sprintf("%s/crew/%d", base, c.ID)
	f.client.PostJSON(f.base+"/transport/jobs", map[string]any{
		"mode": "road", "date": f.Prop.BusinessDate.String(), "job_type": "linen", "leaves_at": "09:00", "vehicle_id": v.ID, "crew": map[string]any{"in_charge_id": c.ID},
	}).AssertRedirectContains(f.base + "/transfers")
	f.client.DeleteJSON(van, nil).AssertInvalid("archive")
	f.client.DeleteJSON(crew, nil).AssertInvalid("archive")

	historical := f.Prop.BusinessDate.AddDays(-1)
	_, err = db.Exec(ctx, "update transport_runs set date = ? where property_id = ?", historical, f.Prop.ID)
	must(t, err)
	f.client.DeleteJSON(van, nil).AssertRedirect(base + "/vehicles")
	f.client.DeleteJSON(crew, nil).AssertRedirect(base + "/crew")
	f.client.Get(base + "/vehicles").AssertInertia("Settings/Transportation").AssertDontSee(v.Name)
	f.client.Get(base + "/crew").AssertInertia("Settings/Transportation").AssertDontSee(c.Name)
	f.client.Get(f.base + "/transfers?date=" + historical.String()).AssertInertia("Operations/Transfers").AssertSee(v.Name).AssertSee(c.Name)
	f.client.PostJSON(base+"/vehicles", map[string]string{"name": v.Name, "mode": "road"}).AssertRedirect(base + "/vehicles")
	f.client.PostJSON(base+"/crew", map[string]string{"name": c.Name}).AssertRedirect(base + "/crew")
}
