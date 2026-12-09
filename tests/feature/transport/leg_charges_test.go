package transport_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

func TestScheduledBoatFareSplitsByAgeAndChangesDeparture(t *testing.T) {
	f := setup(t, true)
	speed := f.childFare(t)
	route := f.route(t, models.TransportBoat, nil, nil)
	in := f.departure(t, route.ID, models.DirectionIn, "09:00", "09:45", &speed.ID)
	f.boatLeg(in)
	leg := f.leg(t, models.TransportBoat)
	original := f.addOns(t)
	if len(original) != 2 {
		t.Fatalf("expected adult and child fares, got %+v", original)
	}
	assertCharge(t, original[0], speed.ID, 2, "35.00")
	assertCharge(t, original[1], speed.ID, 1, "17.50")
	for _, charge := range original {
		if charge.ServiceDate != nil {
			t.Fatalf("confirmed stay fare unexpectedly dated: %+v", charge)
		}
	}
	f.assertLinks(t, leg.ID, 2)

	ferry := f.fare(t, "Ferry", "FERRY", "20.00", true)
	f.boatLeg(f.departure(t, route.ID, models.DirectionIn, "13:00", "13:45", &ferry.ID))
	next := f.addOns(t)
	if len(next) != 1 || f.leg(t, models.TransportBoat).ID != leg.ID {
		t.Fatalf("fare must be replaced on the same leg: %+v", next)
	}
	assertCharge(t, next[0], ferry.ID, 3, "20.00")
	f.assertLinks(t, leg.ID, 1)
	for _, charge := range original {
		f.client.AssertDatabaseMissing("stay_add_ons", db.Values{"id": charge.ID})
	}
}

func TestPostedFareIsKeptAndCheckedInOutFareTakesBusinessDate(t *testing.T) {
	f := setup(t, true)
	speed := f.childFare(t)
	route := f.route(t, models.TransportBoat, nil, nil)
	out := f.departure(t, route.ID, models.DirectionOut, "09:00", "09:45", &speed.ID)
	f.boatLeg(out)
	leg := f.leg(t, models.TransportBoat)
	f.client.PostJSON(f.stayURL+"/status", map[string]string{"status": "checked_in"}).AssertRedirectContains("/stays/")
	posted := f.addOns(t)
	if len(posted) != 2 {
		t.Fatalf("expected two posted fare rows: %+v", posted)
	}
	for _, row := range posted {
		if row.FolioLineID == nil {
			t.Fatalf("fare %d did not post", row.ID)
		}
		f.client.AssertDatabaseHas("folio_lines", db.Values{"id": *row.FolioLineID, "idempotency_key": fmt.Sprintf("addon:%d", row.ID)})
	}
	ferry := f.fare(t, "Ferry", "FERRY", "20.00", true)
	f.boatLeg(f.departure(t, route.ID, models.DirectionOut, "13:00", "13:45", &ferry.ID))
	charges := f.addOns(t)
	if len(charges) != 3 || charges[0].ID != posted[0].ID || charges[1].ID != posted[1].ID {
		t.Fatalf("posted rows were not kept: %+v", charges)
	}
	newCharge := charges[2]
	assertCharge(t, newCharge, ferry.ID, 3, "20.00")
	if newCharge.ServiceDate == nil || newCharge.ServiceDate.String() != "2026-10-10" {
		t.Fatalf("outbound fare service date: %v", newCharge.ServiceDate)
	}
	f.assertLinks(t, leg.ID, 3)
	lineID := *posted[0].FolioLineID
	f.client.AssertDatabaseHas("folio_lines", db.Values{"id": lineID, "amount": "70.00", "description": "Speedboat · Boat out"})
	f.client.PostJSON(fmt.Sprintf("%s/folio-lines/%d/reversals", f.stayURL, lineID), nil).
		AssertRedirect(f.stayURL + "/folio")
	f.client.AssertDatabaseHas("folio_lines", db.Values{"reversal_of_id": lineID, "amount": "-70.00"})
	f.client.AssertDatabaseHas("folio_lines", db.Values{"id": lineID, "amount": "70.00"})
	audit := f.base + "/night-audit"
	f.client.Post(audit, nil).AssertRedirect(audit)
	f.client.Post(audit, nil).AssertRedirect(audit)
	f.client.AssertDatabaseHas("folio_lines", db.Values{"idempotency_key": fmt.Sprintf("addon:%d", newCharge.ID),
		"amount": "60.00", "posting_date": "2026-10-10"})
}

func TestRoadLegChargesAndCancellation(t *testing.T) {
	f := setup(t, true)
	shared := f.fare(t, "Airport van", "VAN", "40.00", true)
	car := f.fare(t, "Private car", "CAR", "150.00", false)
	route := f.route(t, models.TransportRoad, &shared.ID, &car.ID)
	url := f.stayURL + "/transport/road/in"
	body := map[string]any{"charge_type": "per_person", "route_id": route.ID, "time": "10:30", "flight_number": "ak 6231", "bags": 2}
	f.client.PutJSON(url, body).AssertRedirect(f.stayURL + "/transport")
	f.assertOnlyCharge(t, shared.ID, 3, "40.00")
	leg := f.leg(t, models.TransportRoad)
	f.client.AssertDatabaseHas("stay_transport_legs", db.Values{"id": leg.ID, "flight_number": "AK 6231", "bags": 2})
	body["charge_type"] = "private"
	f.client.PutJSON(url, body).AssertRedirect(f.stayURL + "/transport")
	f.assertOnlyCharge(t, car.ID, 1, "150.00")
	body["charge_type"] = "included"
	f.client.PutJSON(url, body).AssertRedirect(f.stayURL + "/transport")
	if rows := f.addOns(t); len(rows) != 0 {
		t.Fatalf("included transfer kept old charges: %+v", rows)
	}
	body["charge_type"] = "per_person"
	f.client.PutJSON(url, body).AssertRedirect(f.stayURL + "/transport")
	f.client.PostJSON(f.stayURL+"/cancel", map[string]any{"do_not_charge": true, "reason": "Guest cancelled", "remove_add_ons": true}).
		AssertRedirectContains("/stays/")
	f.assertLinks(t, leg.ID, 0)
	if rows := f.addOns(t); len(rows) != 0 {
		t.Fatalf("cancellation kept unposted fares: %+v", rows)
	}
}

func TestNoFareCharterOwnAndPackageAddNothing(t *testing.T) {
	f := setup(t, true)
	fare := f.childFare(t)
	route := f.route(t, models.TransportBoat, nil, nil)
	noFare := f.departure(t, route.ID, models.DirectionIn, "07:00", "07:45", nil)
	f.boatLeg(noFare)
	f.client.PutJSON(f.stayURL+"/transport/boat/in", map[string]any{"charge_type": "private", "time": "10:30"}).
		AssertRedirect(f.stayURL + "/transport")
	f.client.PutJSON(f.stayURL+"/transport/boat/out", map[string]any{"charge_type": "own", "time": "11:30"}).
		AssertRedirect(f.stayURL + "/transport")
	inclusion := models.RatePlanInclusion{PropertyID: f.Prop.ID, ChargeItemID: fare.ID, RatePlanID: f.Plan.ID, ChargingUnit: models.ChargingPerGuest}
	must(t, model.Create(f.client.Context(), &inclusion))
	f.boatLeg(f.departure(t, route.ID, models.DirectionIn, "09:00", "09:45", &fare.ID))
	if rows := f.addOns(t); len(rows) != 0 {
		t.Fatalf("no-fare and included legs charged: %+v", rows)
	}
	f.client.AssertDatabaseCount("stay_transport_legs", 2)
}

func (f transportFixture) assertOnlyCharge(t *testing.T, item int64, qty int, price string) {
	t.Helper()
	charges := f.addOns(t)
	if len(charges) != 1 {
		t.Fatalf("expected one fare row: %+v", charges)
	}
	assertCharge(t, charges[0], item, qty, price)
}

func assertCharge(t *testing.T, row models.StayAddOn, item int64, qty int, price string) {
	t.Helper()
	if row.ChargeItemID != item || row.Quantity != qty || !row.UnitAmount.Equal(numeric.MustParse(price)) {
		t.Fatalf("got item %d qty %d at %s, want item %d qty %d at %s", row.ChargeItemID, row.Quantity, row.UnitAmount, item, qty, price)
	}
}

func TestBoatPartyChangeRepricesOnlyTheLinkedUnpostedFare(t *testing.T) {
	f := setup(t, true)
	speed := f.childFare(t)
	route := f.route(t, models.TransportBoat, nil, nil)
	dep := f.departure(t, route.ID, models.DirectionIn, "09:00", "09:45", &speed.ID)
	f.boatLeg(dep)
	f.client.PutJSON(f.stayURL+"/party", map[string]any{"adults": 1, "child_ages": []int{6}}).AssertRedirect(f.stayURL)
	rows := f.addOns(t)
	if len(rows) != 2 {
		t.Fatalf("expected two fare age groups, got %+v", rows)
	}
	assertCharge(t, rows[0], speed.ID, 1, "35.00")
	assertCharge(t, rows[1], speed.ID, 1, "17.50")
	f.assertLinks(t, f.leg(t, models.TransportBoat).ID, 2)
}

func TestAnExistingManualAddOnDoesNotChargeTheSameFareAgain(t *testing.T) {
	f := setup(t, false)
	fare := f.fare(t, "Speedboat", "SPEED", "35.00", true)
	route := f.route(t, models.TransportBoat, nil, nil)
	dep := f.departure(t, route.ID, models.DirectionIn, "09:00", "09:45", &fare.ID)
	f.client.PostJSON(f.stayURL+"/add-ons", map[string]any{"charge_item_id": fare.ID}).AssertRedirect(f.stayURL)
	f.boatLeg(dep)
	f.assertOnlyCharge(t, fare.ID, 2, "35.00")
	f.assertLinks(t, f.leg(t, models.TransportBoat).ID, 0)
}
