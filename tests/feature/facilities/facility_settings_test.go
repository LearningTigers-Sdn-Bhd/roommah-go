package facilities_test

import (
	"net/http"
	"testing"

	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/actions/access"
	"app/actions/ledger"
	"app/database/factories"
	"app/features"
	"app/models"
)

func TestFacilitySettingsCreateValidationAndCatalogues(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	base := "/p/" + w.prop.Code + "/settings/facilities"

	w.client.ActingAs(w.owner).WithoutRedirects().PostJSON(base, map[string]any{
		"name": "Riverside Hall", "booked_by": "item", "capacity": 1,
		"rate_basis": "day", "default_amount": "1500.00", "active": true,
	}).AssertStatus(http.StatusFound)

	hall, err := model.Query[models.Facility]().WhereEq("property_id", w.prop.ID).WhereEq("name", "Riverside Hall").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	item, err := model.Query[models.ChargeItem]().WhereEq("id", hall.ChargeItemID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tc, err := model.Query[models.TransactionCode]().WhereEq("id", item.TransactionCodeID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if hall.Kind != models.FacilityKindFacility || tc.Code != "RIVERSIDE_HALL" || tc.Category != models.CatFacility || item.DefaultAmount.String() != "1500.00" {
		t.Fatalf("created facility=%+v item=%+v tc=%+v", hall, item, tc)
	}

	w.client.ActingAs(w.owner).PostJSON(base, map[string]any{
		"name": "riverside HALL", "booked_by": "item", "capacity": 1, "rate_basis": "day", "default_amount": "100.00", "active": true,
	}).AssertInvalid("name")

	if _, err := access.CreateChargeItem(ctx, w.prop, w.owner, access.ChargeItemInput{
		Name: "Kayak", Code: "KAYAK_CI", Category: models.CatFee, ChargingUnit: models.ChargingPerItem, Active: true,
	}); err != nil {
		t.Fatal(err)
	}
	w.client.ActingAs(w.owner).PostJSON(base, map[string]any{
		"name": "kayak", "booked_by": "item", "capacity": 5, "rate_basis": "hour", "default_amount": "40.00", "active": true,
	}).AssertInvalid("name")
	w.client.ActingAs(w.owner).PostJSON(base, map[string]any{
		"name": "BBQ pit", "booked_by": "item", "capacity": 3, "rate_basis": "session", "charge_by_hand": false, "active": true,
	}).AssertInvalid("default_amount")
	w.client.ActingAs(w.owner).PostJSON("/p/"+w.prop.Code+"/settings/charge-items", map[string]any{
		"name": "Spa", "code": "SPA", "category": "facility", "charging_unit": "per_item", "active": true,
	}).AssertInvalid("category")
}

func TestFacilitySettingsTaxesAndChargeByHand(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	base := "/p/" + w.prop.Code + "/settings/facilities"
	hall := w.hall()
	tax := w.client.Create(factories.Tax.For("property", *w.prop))

	w.client.ActingAs(w.owner).PutJSON(base+"/"+itoa(hall.ID), map[string]any{
		"name": "Riverside Hall", "code": "RIVER_HALL", "booked_by": "item", "capacity": 1,
		"rate_basis": "day", "default_amount": "1500.00", "active": true, "tax_ids": []int64{tax.ID},
	}).AssertRedirect(base + "/" + itoa(hall.ID))

	w.client.ActingAs(w.owner).PutJSON(base+"/"+itoa(hall.ID), map[string]any{
		"name": "River Hall", "code": "RIVER_HALL", "booked_by": "item", "capacity": 1,
		"rate_basis": "day", "charge_by_hand": true, "default_amount": "900.00", "active": false,
	}).AssertRedirect(base + "/" + itoa(hall.ID))

	item, _ := model.Query[models.ChargeItem]().WhereEq("id", hall.ChargeItemID).First(ctx)
	tc, _ := model.Query[models.TransactionCode]().WhereEq("id", item.TransactionCodeID).First(ctx)
	if item.DefaultAmount != nil || item.Active || tc.Code != "RIVER_HALL" {
		t.Fatalf("updated item=%+v tc=%+v", item, tc)
	}
	if n := w.count("select count(*) from tax_transaction_codes where transaction_code_id = ? and tax_id = ?", tc.ID, tax.ID); n != 1 {
		t.Fatalf("tax link lost: %d", n)
	}
}

func TestFacilitySettingsReorderAndSessions(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	facBase := "/p/" + w.prop.Code + "/settings/facilities"
	actBase := "/p/" + w.prop.Code + "/settings/activities"

	safari := w.facility("River Safari", models.FacilityByPerson, 12, models.RateBasisEach, "120.00", func(in *ledger.FacilityInput) {
		in.Kind, in.NeedsGuide, in.NeedsBoat = models.FacilityKindActivity, true, true
	})
	walk := w.facility("Night Walk", models.FacilityByPerson, 20, models.RateBasisEach, "80.00", func(in *ledger.FacilityInput) {
		in.Kind = models.FacilityKindActivity
	})
	hall := w.hall()

	w.client.ActingAs(w.owner).PutJSON(actBase+"/order", map[string]any{"ids": []int64{walk.ID, safari.ID}}).AssertRedirect(actBase)
	rows, err := ledger.FacilityRows(ctx, w.prop.ID, models.FacilityKindActivity)
	if err != nil || len(rows) != 2 || rows[0].ID != walk.ID || rows[1].ID != safari.ID {
		t.Fatalf("reordered activities = %+v %v", rows, err)
	}
	w.client.ActingAs(w.owner).PutJSON(actBase+"/order", map[string]any{"ids": []int64{walk.ID, hall.ID}}).AssertInvalid("facility")
	w.client.ActingAs(w.owner).Get(facBase + "/" + itoa(safari.ID)).AssertNotFound()
	w.client.ActingAs(w.owner).Get(actBase + "/" + itoa(hall.ID)).AssertNotFound()

	if _, err := ledger.AddFacilitySessions(ctx, w.prop, w.owner, safari.ID, "10:00", "12:00", 0); err != nil {
		t.Fatal(err)
	}
	w.client.ActingAs(w.owner).PostJSON(actBase+"/"+itoa(safari.ID)+"/sessions", map[string]any{
		"starts_at": "08:00", "ends_at": "15:00", "length": 120,
	}).AssertRedirect(actBase + "/" + itoa(safari.ID))
	sessions, err := ledger.FacilitySessions(ctx, w.prop.ID, safari.ID)
	if err != nil || len(sessions) != 3 || sessions[0].StartsAt != "08:00" || sessions[2].EndsAt != "14:00" {
		t.Fatalf("sessions = %+v %v", sessions, err)
	}
	w.client.ActingAs(w.owner).PutJSON(actBase+"/"+itoa(safari.ID)+"/sessions/"+itoa(sessions[0].ID), map[string]any{
		"starts_at": "06:30", "ends_at": "08:30",
	}).AssertRedirect(actBase + "/" + itoa(safari.ID))
	w.client.ActingAs(w.owner).Delete(actBase + "/" + itoa(safari.ID) + "/sessions/" + itoa(sessions[0].ID)).AssertRedirect(actBase + "/" + itoa(safari.ID))
	if n := w.count("select count(*) from facility_sessions where facility_id = ?", safari.ID); n != 2 {
		t.Fatalf("sessions count = %d", n)
	}
}

func TestFacilitySettingsBookedByLockKindMoveAndFeatureGate(t *testing.T) {
	w := newWorld(t)
	ctx := w.client.Context()
	facBase := "/p/" + w.prop.Code + "/settings/facilities"
	actBase := "/p/" + w.prop.Code + "/settings/activities"
	walk := w.facility("Night Walk", models.FacilityByPerson, 20, models.RateBasisEach, "80.00", func(in *ledger.FacilityInput) {
		in.Kind = models.FacilityKindActivity
	})
	e := w.weddingOn20Oct()
	b := w.mustBookEvent(e, input(walk, at("20:00", "22:00", 4)))

	_, err := ledger.UpdateFacility(ctx, w.prop, w.owner, walk.ID, ledger.FacilityInput{
		Name: "Night Walk", BookedBy: models.FacilityByItem, Capacity: 20, RateBasis: models.RateBasisEach, DefaultAmount: money("80.00"), Active: true,
	})
	w.refusal(err, "booked_by_locked")
	_, err = ledger.ChangeFacilityKind(ctx, w.prop, w.owner, walk.ID, models.FacilityKindFacility)
	w.refusal(err, "has_live_bookings")

	if _, err := ledger.CancelFacilityBooking(ctx, w.prop, w.owner, b.ID); err != nil {
		t.Fatal(err)
	}
	w.client.ActingAs(w.owner).PostJSON(actBase+"/"+itoa(walk.ID)+"/kind", nil).AssertRedirect(facBase + "/" + itoa(walk.ID))
	moved, _ := model.Query[models.Facility]().WhereEq("id", walk.ID).First(ctx)
	if moved.Kind != models.FacilityKindFacility {
		t.Fatalf("kind = %s", moved.Kind)
	}
	if err := feature.For(w.prop).Deactivate(ctx, features.Facilities); err != nil {
		t.Fatal(err)
	}
	w.client.ActingAs(w.owner).Get(facBase).AssertNotFound()
	w.client.ActingAs(w.owner).Get(actBase).AssertNotFound()
}
