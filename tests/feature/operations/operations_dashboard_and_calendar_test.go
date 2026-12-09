package operations_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestDashboardTilesAndCleaningPermissionGate(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ut := client.Create(factories.UnitType.For("property", prop))
	u1 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut).State(func(_ *factory.Faker, u *models.Unit) { u.Name = "A-101" }))
	u2 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut).State(func(_ *factory.Faker, u *models.Unit) { u.Name = "A-102" }))
	u3 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut).State(func(_ *factory.Faker, u *models.Unit) { u.Name = "A-103" }))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut).State(func(_ *factory.Faker, p *models.RatePlan) { p.NightlyRate = numeric.MustParse("200.00") }))
	biz := prop.BusinessDate

	if _, err := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(u1.ID), RatePlanID: plan.ID,
		ArrivalDate: biz, DepartureDate: biz.AddDays(2), Adults: 2, GuestName: "Arriving Guest",
	}); err != nil {
		t.Fatal(err)
	}
	depStay, err := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(u2.ID), RatePlanID: plan.ID,
		ArrivalDate: biz.AddDays(-1), DepartureDate: biz, Adults: 2, GuestName: "Departing Guest",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.TransitionStayStatus(client.Context(), &prop, &owner, depStay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	if _, err := inventory.CreateUnitBlock(client.Context(), &prop, &owner, inventory.UnitBlockInput{
		UnitID: u3.ID, Reason: models.BlockMaintenance, StartsOn: biz, EndsOn: biz.AddDays(1),
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Get("/p/"+prop.Code+"/dashboard?tab=today").
		AssertOK().AssertInertia("Dashboard/Show").
		AssertProp("dashboard.arrivals.remaining", 1).
		AssertProp("dashboard.departures.remaining", 1).
		AssertProp("dashboard.cleaning.blocked", 1).
		AssertProp("dashboard.tonight.occupied", 1).
		AssertProp("dashboard.todoTotal", 2)

	// Finance role lacks cleaning.view so the cleaning tile must be nil.
	finance := client.Create(factories.User.State(factories.ForProperty(prop)))
	fixtures.AttachMembership(t, client, prop, finance, fixtures.SeedRoleByDefault(t, client, prop, models.RoleFinance))
	client.ActingAs(&finance).Get("/p/"+prop.Code+"/dashboard?tab=today").
		AssertOK().AssertInertia("Dashboard/Show").AssertProp("dashboard.cleaning", nil)
}

func TestCalendarAndDailyOperationsTabs(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ut := client.Create(factories.UnitType.For("property", prop))
	u1 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))

	arrStay, err := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(u1.ID), RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate, DepartureDate: prop.BusinessDate.AddDays(2), Adults: 2, GuestName: "Arriving Guest",
	})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Get("/p/"+prop.Code+"/calendar?days=14").
		AssertOK().AssertInertia("Calendar/Index").AssertProp("calendar.days", 14)

	client.ActingAs(&owner).Get("/p/"+prop.Code+"/operations?tab=arrivals").
		AssertOK().AssertInertia("Operations/Index").
		AssertProp("operations.arrivalsCount", 1).
		AssertProp("operations.inHouseCount", 0)

	client.ActingAs(&owner).Post(fmt.Sprintf("/p/%s/stays/%d/status", prop.Code, arrStay.ID), url.Values{
		"status": {string(models.StayCheckedIn)},
	}).AssertRedirect(fmt.Sprintf("/p/%s/stays/%d", prop.Code, arrStay.ID))

	client.ActingAs(&owner).Get("/p/"+prop.Code+"/operations?tab=in_house").
		AssertOK().AssertInertia("Operations/Index").AssertProp("operations.inHouseCount", 1)
}

func TestTimelineMoveAndExtendRepricesViaRateQuote(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ut := client.Create(factories.UnitType.For("property", prop))
	u1 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	u2 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut).State(func(_ *factory.Faker, p *models.RatePlan) { p.NightlyRate = numeric.MustParse("180.00") }))

	biz := prop.BusinessDate
	baseRate, highRate := numeric.MustParse("180.00"), numeric.MustParse("250.00")
	if err := inventory.SaveDailyRates(client.Context(), &prop, &owner, plan.ID, ut.ID, []inventory.DailyRateEntry{
		{Date: biz, Amount: &baseRate},
		{Date: biz.AddDays(1), Amount: &baseRate},
		{Date: biz.AddDays(2), Amount: &highRate},
	}); err != nil {
		t.Fatal(err)
	}

	stay, err := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(u1.ID), RatePlanID: plan.ID,
		ArrivalDate: biz, DepartureDate: biz.AddDays(2), Adults: 2, GuestName: "Timeline Guest",
	})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).PostJSON(fmt.Sprintf("/p/%s/stays/%d/timeline-preview", prop.Code, stay.ID), map[string]any{
		"unit_id": u2.ID, "arrival_date": biz.String(), "departure_date": biz.AddDays(3).String(),
	}).AssertOK().
		AssertJSONPath("available", true).
		AssertJSONPath("addedNights", float64(1)).
		AssertJSONPath("oldTotal", "360.00").
		AssertJSONPath("newTotal", "610.00").
		AssertJSONPath("priceDelta", "250.00")

	client.ActingAs(&owner).From("/p/"+prop.Code+"/calendar").
		Put(fmt.Sprintf("/p/%s/stays/%d/timeline", prop.Code, stay.ID), url.Values{
			"unit_id": {fixtures.Itoa(u2.ID)}, "arrival_date": {biz.String()},
			"departure_date": {biz.AddDays(3).String()}, "reason": {"Guest extended and moved"},
		}).AssertRedirect("/p/" + prop.Code + "/calendar")

	updated, err := model.Find[models.Stay](client.Context(), stay.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.UnitID == nil || *updated.UnitID != u2.ID || updated.DepartureDate != biz.AddDays(3) {
		t.Fatalf("expected u2 and %s, got unit %v dep %s", biz.AddDays(3), updated.UnitID, updated.DepartureDate)
	}
}

func TestTimelineChecksRestrictionsAvailabilityAndPreservesPostedLines(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ut := client.Create(factories.UnitType.For("property", prop))
	u1 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut).State(func(_ *factory.Faker, p *models.RatePlan) { p.NightlyRate = numeric.MustParse("180.00") }))

	biz := prop.BusinessDate
	baseRate, stopSell := numeric.MustParse("180.00"), true
	if err := inventory.SaveDailyRates(client.Context(), &prop, &owner, plan.ID, ut.ID, []inventory.DailyRateEntry{
		{Date: biz, Amount: &baseRate},
		{Date: biz.AddDays(1), Amount: &baseRate},
		{Date: biz.AddDays(2), Amount: &baseRate, StopSell: &stopSell},
	}); err != nil {
		t.Fatal(err)
	}
	stay, err := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(u1.ID), RatePlanID: plan.ID,
		ArrivalDate: biz, DepartureDate: biz.AddDays(2), Adults: 2, GuestName: "InHouse Guest",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.TransitionStayStatus(client.Context(), &prop, &owner, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.PostNightCharge(client.Context(), &prop, &owner, stay.ID, new(biz)); err != nil {
		t.Fatal(err)
	}
	linesBefore, _ := db.SelectOne[int64](client.Context(), "select count(*) from folio_lines")

	// Checked-in arrival is locked.
	client.ActingAs(&owner).From("/p/"+prop.Code+"/calendar").
		Put(fmt.Sprintf("/p/%s/stays/%d/timeline", prop.Code, stay.ID), url.Values{
			"unit_id": {fixtures.Itoa(u1.ID)}, "arrival_date": {biz.AddDays(1).String()}, "departure_date": {biz.AddDays(2).String()},
		}).AssertInvalid("departure_date")

	// Operations cannot override stop_sell; Owner can with a reason.
	ops := client.Create(factories.User.State(factories.ForProperty(prop)))
	fixtures.AttachMembership(t, client, prop, ops, fixtures.SeedRoleByDefault(t, client, prop, models.RoleOperations))
	client.ActingAs(&ops).From("/p/"+prop.Code+"/calendar").
		Put(fmt.Sprintf("/p/%s/stays/%d/timeline", prop.Code, stay.ID), url.Values{
			"unit_id": {fixtures.Itoa(u1.ID)}, "arrival_date": {biz.String()},
			"departure_date": {biz.AddDays(3).String()}, "restriction_override_reason": {"No override perm"},
		}).AssertInvalid("restriction_override_reason")

	client.ActingAs(&owner).From("/p/"+prop.Code+"/calendar").
		Put(fmt.Sprintf("/p/%s/stays/%d/timeline", prop.Code, stay.ID), url.Values{
			"unit_id": {fixtures.Itoa(u1.ID)}, "arrival_date": {biz.String()},
			"departure_date": {biz.AddDays(3).String()}, "restriction_override_reason": {"Owner approved"},
		}).AssertRedirect("/p/" + prop.Code + "/calendar")

	// Shortening unposted future nights leaves posted folio lines untouched.
	client.ActingAs(&owner).From("/p/"+prop.Code+"/calendar").
		Put(fmt.Sprintf("/p/%s/stays/%d/timeline", prop.Code, stay.ID), url.Values{
			"unit_id": {fixtures.Itoa(u1.ID)}, "arrival_date": {biz.String()}, "departure_date": {biz.AddDays(1).String()},
		}).AssertRedirect("/p/" + prop.Code + "/calendar")

	linesAfter, _ := db.SelectOne[int64](client.Context(), "select count(*) from folio_lines")
	if linesAfter != linesBefore {
		t.Fatalf("expected posted folio_lines to stay %d, got %d", linesBefore, linesAfter)
	}
}

func TestTimelineRefusesConflictingUnitMove(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ut := client.Create(factories.UnitType.For("property", prop))
	u1 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	u2 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))
	biz := prop.BusinessDate

	stay, err := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(u1.ID), RatePlanID: plan.ID,
		ArrivalDate: biz, DepartureDate: biz.AddDays(2), Adults: 1, GuestName: "Moving Guest",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(u2.ID), RatePlanID: plan.ID,
		ArrivalDate: biz, DepartureDate: biz.AddDays(2), Adults: 1, GuestName: "Blocking Guest",
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).From("/p/"+prop.Code+"/calendar").
		Put(fmt.Sprintf("/p/%s/stays/%d/timeline", prop.Code, stay.ID), url.Values{
			"unit_id": {fixtures.Itoa(u2.ID)}, "arrival_date": {biz.String()}, "departure_date": {biz.AddDays(2).String()},
		}).AssertInvalid("unit_id")
}

func TestTimelineRefusesRemovingPostedNight(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ut := client.Create(factories.UnitType.For("property", prop))
	u1 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut).State(func(_ *factory.Faker, p *models.RatePlan) { p.NightlyRate = numeric.MustParse("150.00") }))

	biz := prop.BusinessDate
	stay, err := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(u1.ID), RatePlanID: plan.ID,
		ArrivalDate: biz.AddDays(-1), DepartureDate: biz.AddDays(2), Adults: 1, GuestName: "Posted Night Guest",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.TransitionStayStatus(client.Context(), &prop, &owner, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.PostNightCharge(client.Context(), &prop, &owner, stay.ID, new(biz.AddDays(-1))); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.PostNightCharge(client.Context(), &prop, &owner, stay.ID, new(biz)); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).From("/p/"+prop.Code+"/calendar").
		Put(fmt.Sprintf("/p/%s/stays/%d/timeline", prop.Code, stay.ID), url.Values{
			"unit_id": {fixtures.Itoa(u1.ID)}, "arrival_date": {biz.AddDays(-1).String()}, "departure_date": {biz.String()},
		}).AssertInvalid("departure_date")
}

func TestOperationsRoutesEnforcePermissionsAndCrossPropertyIsolation(t *testing.T) {
	client := tests.New(t)
	propA := client.Create(factories.Property)
	propB := client.Create(factories.Property)
	ownerA := client.Create(factories.OwnerOf(propA))
	ownerB := client.Create(factories.OwnerOf(propB))

	cleanerA := client.Create(factories.User.State(factories.ForProperty(propA)))
	fixtures.AttachMembership(t, client, propA, cleanerA, fixtures.SeedRoleByDefault(t, client, propA, models.RoleCleaning))
	financeA := client.Create(factories.User.State(factories.ForProperty(propA)))
	fixtures.AttachMembership(t, client, propA, financeA, fixtures.SeedRoleByDefault(t, client, propA, models.RoleFinance))

	utA := client.Create(factories.UnitType.For("property", propA))
	uA := client.Create(factories.Unit.For("property", propA).For("unit_type", utA))
	planA := client.Create(factories.RatePlan.For("property", propA).For("unit_type", utA))
	stayA, _ := ledger.CreateStay(client.Context(), &propA, &ownerA, ledger.CreateStayInput{
		UnitTypeID: utA.ID, UnitID: new(uA.ID), RatePlanID: planA.ID,
		ArrivalDate: propA.BusinessDate, DepartureDate: propA.BusinessDate.AddDays(2), Adults: 1, GuestName: "Guest A",
	})
	utB := client.Create(factories.UnitType.For("property", propB))
	uB := client.Create(factories.Unit.For("property", propB).For("unit_type", utB))
	planB := client.Create(factories.RatePlan.For("property", propB).For("unit_type", utB))
	stayB, _ := ledger.CreateStay(client.Context(), &propB, &ownerB, ledger.CreateStayInput{
		UnitTypeID: utB.ID, UnitID: new(uB.ID), RatePlanID: planB.ID,
		ArrivalDate: propB.BusinessDate, DepartureDate: propB.BusinessDate.AddDays(2), Adults: 1, GuestName: "Guest B",
	})

	client.ActingAs(&cleanerA).Get("/p/" + propA.Code + "/dashboard").AssertForbidden()
	client.ActingAs(&cleanerA).Get("/p/" + propA.Code + "/calendar").AssertForbidden()
	client.ActingAs(&cleanerA).Get("/p/" + propA.Code + "/operations").AssertForbidden()

	client.ActingAs(&financeA).PostJSON(fmt.Sprintf("/p/%s/stays/%d/timeline-preview", propA.Code, stayA.ID), map[string]any{
		"unit_id": uA.ID, "arrival_date": propA.BusinessDate.String(), "departure_date": propA.BusinessDate.AddDays(3).String(),
	}).AssertForbidden()
	client.ActingAs(&financeA).Put(fmt.Sprintf("/p/%s/stays/%d/timeline", propA.Code, stayA.ID), url.Values{
		"unit_id": {fixtures.Itoa(uA.ID)}, "arrival_date": {propA.BusinessDate.String()}, "departure_date": {propA.BusinessDate.AddDays(3).String()},
	}).AssertForbidden()

	client.ActingAs(&ownerA).Get("/p/" + propB.Code + "/dashboard").AssertNotFound()
	client.ActingAs(&ownerA).Get("/p/" + propB.Code + "/calendar").AssertNotFound()
	client.ActingAs(&ownerA).Get("/p/" + propB.Code + "/operations").AssertNotFound()
	client.ActingAs(&ownerA).PostJSON(fmt.Sprintf("/p/%s/stays/%d/timeline-preview", propA.Code, stayB.ID), map[string]any{
		"unit_id": uA.ID, "arrival_date": propA.BusinessDate.String(), "departure_date": propA.BusinessDate.AddDays(2).String(),
	}).AssertNotFound()
	client.ActingAs(&ownerA).Put(fmt.Sprintf("/p/%s/stays/%d/timeline", propA.Code, stayB.ID), url.Values{
		"unit_id": {fixtures.Itoa(uA.ID)}, "arrival_date": {propA.BusinessDate.String()}, "departure_date": {propA.BusinessDate.AddDays(2).String()},
	}).AssertNotFound()
	client.ActingAs(&ownerA).Put(fmt.Sprintf("/p/%s/stays/%d/timeline", propA.Code, stayA.ID), url.Values{
		"unit_id": {fixtures.Itoa(uB.ID)}, "arrival_date": {propA.BusinessDate.String()}, "departure_date": {propA.BusinessDate.AddDays(2).String()},
	}).AssertNotFound()
}
