package transport_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func TestBoatBoardSailingsAndManifest(t *testing.T) {
	f := setup(t, false)
	route := f.route(t, models.TransportBoat, nil, nil)
	dep := f.departure(t, route.ID, models.DirectionIn, "09:00", "09:45", nil)
	f.boatLeg(dep)
	board, day := f.base+"/boats", f.stay.ArrivalDate.String()
	f.client.Get(board).AssertInertia("Operations/Boats").AssertProp("board.sailings.0.main", true).
		AssertProp("board.sailings.0.pax", 2).AssertProp("board.sailings.0.limit", 20)
	departureURL := fmt.Sprintf("%s/departures/%d", board, dep.ID)
	f.client.PutJSON(departureURL+"/cancellation", map[string]any{"date": day, "cancelled": true}).AssertInvalid("sailing")
	f.client.PostJSON(board+"/sailings", map[string]any{"date": day, "departure_id": dep.ID}).AssertRedirect(board + "?date=" + day)
	run, err := model.Query[models.TransportRun]().WhereEq("property_id", f.Prop.ID).WhereEq("departure_id", dep.ID).OrderByDesc("id").First(f.client.Context())
	must(t, err)
	leg := f.leg(t, models.TransportBoat)
	f.client.PutJSON(fmt.Sprintf("%s/transport/legs/%d/tick", f.base, leg.ID), map[string]any{"ticked": true}).AssertRedirectContains("/")
	f.client.PostJSON(board+"/trips/move", map[string]any{"date": day, "leg_ids": []int64{leg.ID}, "run_id": run.ID}).
		AssertRedirect(board + "?date=" + day)
	f.client.AssertDatabaseHas("stay_transport_legs", db.Values{"id": leg.ID, "run_id": run.ID, "ticked_at": nil})
	f.client.AssertDatabaseHas("stays", db.Values{"id": f.stay.ID, "status": "confirmed"})
	f.client.PostJSON(departureURL+"/reset", map[string]any{"date": day}).AssertInvalid("sailing")
	manifest := f.client.PostJSON(board+"/manifest", map[string]any{"date": day, "format": "csv", "leg_ids": []int64{leg.ID}})
	manifest.AssertOK().AssertHeaderContains("Content-Type", "text/csv").AssertSee("Kuala Besut jetty").
		AssertSee("Aisyah Wong").AssertSee("2 / 20 seats")
	f.client.PostJSON(board+"/manifest", map[string]any{"date": day, "format": "pdf"}).
		AssertOK().AssertHeader("Content-Type", "application/pdf").AssertSee("%PDF")
	f.client.Delete(f.stayURL + "/transport/boat/in").AssertRedirect(f.stayURL + "/transport")
	f.client.PostJSON(departureURL+"/reset", map[string]any{"date": day}).AssertRedirect(board + "?date=" + day)
	f.client.PutJSON(departureURL+"/cancellation", map[string]any{"date": day, "cancelled": true}).AssertRedirect(board + "?date=" + day)
	f.client.PutJSON(f.stayURL+"/transport/boat/in", map[string]any{"charge_type": "per_person", "departure_id": dep.ID}).
		AssertInvalid("departure_id")
	f.client.PutJSON(departureURL+"/cancellation", map[string]any{"date": day, "cancelled": false}).AssertRedirect(board + "?date=" + day)
}

func TestTransfersPutOnVanAndManifest(t *testing.T) {
	f := setup(t, false)
	route := f.route(t, models.TransportRoad, nil, nil)
	f.client.PutJSON(f.stayURL+"/transport/road/in", map[string]any{"charge_type": "included", "route_id": route.ID,
		"time": "10:30", "bags": 2}).AssertRedirect(f.stayURL + "/transport")
	leg := f.leg(t, models.TransportRoad)
	vehicle, driver := f.fleet(t, models.TransportRoad)
	board, day := f.base+"/transfers", f.stay.ArrivalDate.String()
	request := board + "/run?date=" + day
	input := map[string]any{"leg_ids": []int64{leg.ID}, "vehicle_id": vehicle.ID, "driver_id": driver.ID, "time": "11:00"}
	f.client.PutJSON(request, input).AssertRedirect(board + "?date=" + day)
	f.client.PutJSON(request, input).AssertRedirect(board + "?date=" + day)
	f.client.AssertDatabaseCount("transport_runs", 1)
	f.client.Get(board).AssertInertia("Operations/Transfers").AssertProp("board.legs.0.vehicle_name", vehicle.Name).
		AssertProp("board.legs.0.driver_name", driver.Name).AssertProp("board.legs.0.time", "11:00")
	f.client.PostJSON(board+"/manifest", map[string]any{"date": day, "format": "csv"}).AssertOK().
		AssertSee("Van 1").AssertSee("Driver Ali").AssertSee("1 transfers · 2 pax")

	other := setup(t, false)
	otherRoute := other.route(t, models.TransportRoad, nil, nil)
	other.client.PutJSON(other.stayURL+"/transport/road/in", map[string]any{"charge_type": "included",
		"route_id": otherRoute.ID, "time": "10:30", "note": "Other property trip"}).AssertRedirect(other.stayURL + "/transport")
	otherLeg := other.leg(t, models.TransportRoad)
	result := f.client.PostJSON(board+"/manifest", map[string]any{"date": day, "format": "csv", "leg_ids": []int64{otherLeg.ID}}).AssertOK()
	if strings.Contains(string(result.Body), "Van 1") || strings.Contains(string(result.Body), "Other property trip") {
		t.Fatal("export included unselected or cross-property transfers")
	}
	input["leg_ids"] = []int64{leg.ID, otherLeg.ID}
	f.client.PutJSON(request, input).AssertNotFound()
	f.client.PutJSON(request, map[string]any{"leg_ids": []int64{leg.ID}}).AssertRedirect(board + "?date=" + day)
	f.client.AssertDatabaseCount("transport_runs", 0)
	f.client.AssertDatabaseHas("stay_transport_legs", db.Values{"id": leg.ID, "run_id": nil})
}

func TestBoatAndVanJobs(t *testing.T) {
	f := setup(t, false)
	for _, mode := range []models.TransportMode{models.TransportBoat, models.TransportRoad} {
		vehicle, driver := f.fleet(t, mode)
		board := "boats"
		if mode == models.TransportRoad {
			board = "transfers"
		}
		day := f.stay.ArrivalDate.String()
		url := f.base + "/transport/jobs"
		input := map[string]any{"mode": mode, "date": day, "job_type": "other", "leaves_at": "10:30",
			"vehicle_id": vehicle.ID, "crew": map[string]any{"in_charge_id": driver.ID}}
		f.client.PostJSON(url, input).AssertInvalid("note")
		input["note"] = "Collect supplies"
		f.client.PostJSON(url, input).AssertRedirect(f.base + "/" + board + "?date=" + day)
		job, err := model.Query[models.TransportRun]().WhereEq("property_id", f.Prop.ID).WhereEq("mode", mode).First(f.client.Context())
		must(t, err)
		item := fmt.Sprintf("%s/%d", url, job.ID)
		f.client.PutJSON(item+"/done", map[string]any{"done": true}).AssertRedirectContains("/")
		f.client.PutJSON(item, input).AssertInvalid("job_type")
		f.client.PutJSON(item+"/done", map[string]any{"done": false}).AssertRedirectContains("/")
		f.client.Delete(item).AssertRedirectContains("/")
		f.client.AssertDatabaseMissing("transport_runs", db.Values{"id": job.ID})
	}
}

func (f transportFixture) fleet(t *testing.T, mode models.TransportMode) (models.TransportVehicle, models.TransportCrewMember) {
	t.Helper()
	name := "Van 1"
	if mode == models.TransportBoat {
		name = "MV Sand Bay"
	}
	url := f.base + "/settings/transportation"
	f.client.PostJSON(url+"/vehicles", map[string]any{"mode": mode, "name": name, "registration": "SA 1234 B", "seats": 12}).
		AssertRedirect(url + "/vehicles")
	vehicle, err := model.Query[models.TransportVehicle]().WhereEq("property_id", f.Prop.ID).WhereEq("name", name).First(f.client.Context())
	must(t, err)
	crewName := "Driver Ali"
	if mode == models.TransportBoat {
		crewName = "Skipper Awang"
	}
	f.client.PostJSON(url+"/crew", map[string]string{"name": crewName, "works_for": "Kina Tours"}).AssertRedirect(url + "/crew")
	member, err := model.Query[models.TransportCrewMember]().WhereEq("property_id", f.Prop.ID).WhereEq("name", crewName).First(f.client.Context())
	must(t, err)
	return vehicle, member
}
