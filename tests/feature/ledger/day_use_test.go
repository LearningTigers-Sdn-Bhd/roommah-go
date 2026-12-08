package ledger_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestDayUseScheduledChargeCheckInCheckoutAndTaxes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, unitType, plan, unit := dayUseFixtures(t, client)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	if err := access.SeedCatalogues(ctx, &prop); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update taxes set enabled = true where property_id = ?", prop.ID); err != nil {
		t.Fatal(err)
	}
	prefix := fmt.Sprintf("/p/%s/stays", prop.Code)
	client = client.ActingAs(&owner)
	client.Post(prefix, url.Values{
		"stay_type": {"day_use"}, "unit_type_id": {fmt.Sprint(unitType.ID)}, "unit_id": {fmt.Sprint(unit.ID)},
		"rate_plan_id": {fmt.Sprint(plan.ID)}, "arrival_date": {prop.BusinessDate.String()}, "start_time": {"10:00"},
		"hours": {"4"}, "override_total": {"100.00"}, "adults": {"2"}, "guest_name": {"Day guest"},
	}).AssertRedirectContains(prefix + "/")
	stay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("stay_nights", 0)
	stayURL := fmt.Sprintf("%s/%d", prefix, stay.ID)
	client.Get(stayURL+"/folio").AssertOK().
		AssertProp("stay.stayLabel", "Day use · 4h").
		AssertProp("folio.projectedTotal", "108.00").
		AssertProp("folio.unpostedNights", 0).
		AssertProp("folio.rows.0.description", "Day use · 10:00–14:00")
	client.Post(stayURL+"/status", url.Values{"status": {"checked_in"}}).AssertRedirect(stayURL)
	key := fmt.Sprintf("dayuse:%d", stay.ID)
	client.AssertDatabaseHas("folio_lines", db.Values{"idempotency_key": key, "amount": "100.00"})
	client.AssertDatabaseCount("folio_lines", 2)
	client.Get(stayURL+"/folio").AssertOK().AssertProp("folio.balance", "108.00")
	client.Post(stayURL+"/status", url.Values{"status": {"checked_in"}}).AssertInvalid("status")
	client.AssertDatabaseCount("folio_lines", 2)
	stat, err := ledger.SnapshotDailyStatistics(ctx, prop.ID, prop.BusinessDate)
	if err != nil || stat.DayUseSold != 1 || stat.DayUseRevenue.String() != "100.00" || stat.UnitsSold != 0 {
		t.Fatalf("unexpected statistics: %+v, %v", stat, err)
	}
	client.Post(stayURL+"/status", url.Values{"status": {"checked_out"}}).AssertRedirect(stayURL)
	client.AssertDatabaseHas("units", db.Values{"id": unit.ID, "housekeeping_status": "dirty"})
	client.AssertDatabaseHas("cleaning_tasks", db.Values{"stay_id": stay.ID, "unit_id": unit.ID, "idempotency_key": fmt.Sprintf("checkout:%d", stay.ID)})
}

func TestDayUsePastStayAndEarlyVacancy(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, unitType, plan, unit := dayUseFixtures(t, client)
	if err := access.SeedCatalogues(ctx, &prop); err != nil {
		t.Fatal(err)
	}

	past := prop.BusinessDate.AddDays(-1)
	if _, err := db.Exec(ctx, "insert into business_dates(property_id, date, status, opened_at) values (?, ?, 'closed', now())", prop.ID, past); err != nil {
		t.Fatal(err)
	}
	input := ledger.CreateStayInput{StayType: models.StayDayUse, UnitTypeID: unitType.ID, UnitID: &unit.ID, RatePlanID: plan.ID,
		ArrivalDate: past, Adults: 2, GuestName: "Past guest", OverrideTotal: new(numeric.MustParse("150.00"))}
	res, err := ledger.CreatePastStay(ctx, &prop, nil, ledger.PastStayInput{CreateStayInput: input,
		Mode: ledger.PastModePast, AlreadyCheckedOut: true, ArrivalTime: "02:00", DepartureTime: "12:00", Reason: "Entered late"})
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("folio_lines", db.Values{"idempotency_key": fmt.Sprintf("dayuse:%d", res.Stay.ID),
		"amount": "150.00", "service_date": past, "posting_date": prop.BusinessDate})
	client.AssertDatabaseCount("cleaning_tasks", 0)

	client.TravelTo(time.Date(prop.BusinessDate.Year, time.Month(prop.BusinessDate.Month), prop.BusinessDate.Day, 7, 10, 0, 0, time.UTC))
	input.ArrivalDate, input.StartTime, input.Hours, input.GuestName = prop.BusinessDate, "14:00", 3, "Day guest"
	input.OverrideTotal = new(numeric.MustParse("80.00"))
	stay, err := ledger.CreateStay(ctx, &prop, nil, input)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.TransitionStayStatus(ctx, &prop, nil, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	done, err := ledger.TransitionStayStatus(ctx, &prop, nil, stay.ID, models.StayCheckedOut)
	if err != nil {
		t.Fatal(err)
	}
	if done.DayUseVacated == nil || *done.DayUseVacated != 15*60 || done.DayUseAmount.String() != "80.00" {
		t.Fatalf("wrong vacated block: %+v", done)
	}
	free, err := inventory.FreeDayUseUnits(ctx, prop.ID, unitType.ID, prop.BusinessDate, 15*60, 16*60, 0)
	if err != nil || len(free) != 1 {
		t.Fatalf("expected resellable block: %+v, %v", free, err)
	}
}

func dayUseFixtures(t *testing.T, client *laraveltest.Client) (models.Property, models.UnitType, models.RatePlan, models.Unit) {
	t.Helper()
	prop := client.Create(factories.Property)
	unitType := client.Create(factories.UnitType.For("property", prop))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", unitType))
	plan, err := inventory.CreateRatePlan(client.Context(), &prop, nil, inventory.RatePlanInput{
		Name: "Standard", UnitTypeIDs: []int64{unitType.ID}, NightlyRate: numeric.MustParse("100.00"),
	})
	if err != nil {
		t.Fatal(err)
	}
	return prop, unitType, plan, unit
}

func TestDayUseWalkInAndSameDayConversion(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, unitType, plan, unit := dayUseFixtures(t, client)
	if err := access.SeedCatalogues(ctx, &prop); err != nil {
		t.Fatal(err)
	}
	client.TravelTo(time.Date(prop.BusinessDate.Year, time.Month(prop.BusinessDate.Month), prop.BusinessDate.Day, 7, 0, 0, 0, time.UTC))
	stay, err := ledger.CreateStay(ctx, &prop, nil, ledger.CreateStayInput{
		StayType: models.StayDayUse, UnitTypeID: unitType.ID, UnitID: &unit.ID, RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate, StartTime: "02:00", Adults: 2, GuestName: "Walk-in",
		OverrideTotal: new(numeric.MustParse("150.00")), DayUseWalkIn: &ledger.DayUseWalkIn{
			Status: models.StayCheckedOut, EndTime: "12:00",
		},
	})
	if err != nil || stay.Status != models.StayCheckedOut || stay.CheckedInAt.UTC().Hour() != 18 {
		t.Fatalf("walk-in was not settled as of the original times: %+v, %v", stay, err)
	}
	client.AssertDatabaseHas("folio_lines", db.Values{"idempotency_key": fmt.Sprintf("dayuse:%d", stay.ID), "amount": "150.00"})
	client.AssertDatabaseHas("folio_lines", db.Values{"idempotency_key": fmt.Sprintf("payment:dayuse-walk-in:%d", stay.ID), "amount": "-150.00"})

	overnight, err := ledger.CreateStay(ctx, &prop, nil, ledger.CreateStayInput{
		UnitTypeID: unitType.ID, UnitID: &unit.ID, RatePlanID: plan.ID, ArrivalDate: prop.BusinessDate,
		DepartureDate: prop.BusinessDate.AddDays(2), Adults: 2, GuestName: "Changed plans",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.TransitionStayStatus(ctx, &prop, nil, overnight.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	client.TravelTo(time.Date(prop.BusinessDate.Year, time.Month(prop.BusinessDate.Month), prop.BusinessDate.Day, 10, 0, 0, 0, time.UTC))
	converted, err := ledger.CheckOutAsDayUse(ctx, &prop, nil, overnight.ID, ledger.DayUseConversionInput{
		Amount: new(numeric.MustParse("80.00")), CollectCash: true,
	})
	if err != nil || !converted.IsDayUse() || converted.Status != models.StayCheckedOut || converted.DayUseLabel() != "Day use · 3h" {
		t.Fatalf("conversion: %+v, %v", converted, err)
	}
	client.AssertDatabaseCount("stay_nights", 0)
	client.AssertDatabaseHas("folio_lines", db.Values{"idempotency_key": fmt.Sprintf("dayuse:%d", overnight.ID), "amount": "80.00"})
}

func TestDayUseAuditLeavesOverdueStayAndNoNightCharge(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, unitType, plan, unit := dayUseFixtures(t, client)
	if err := access.SeedCatalogues(ctx, &prop); err != nil {
		t.Fatal(err)
	}
	stay, err := ledger.CreateStay(ctx, &prop, nil, ledger.CreateStayInput{
		StayType: models.StayDayUse, UnitTypeID: unitType.ID, UnitID: &unit.ID, RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate, StartTime: "10:00", Hours: 4, Adults: 2, GuestName: "Overdue",
		OverrideTotal: new(numeric.MustParse("100.00")),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.TransitionStayStatus(ctx, &prop, nil, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.RunNightAudit(ctx, &prop, nil, models.AuditTriggerManual, false, ""); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("night_audit_exceptions", db.Values{"stay_id": stay.ID, "type": "day_use_not_extended"})
	client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": "checked_in", "departure_date": stay.ArrivalDate})
	client.AssertDatabaseCount("stay_nights", 0)
	client.AssertDatabaseCount("folio_lines", 1)
}

func TestDayUseCancellationFeeAndReinstatementKeepEnteredPrice(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, unitType, plan, unit := dayUseFixtures(t, client)
	if err := access.SeedCatalogues(ctx, &prop); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `update unit_revenue_policies set charge_type = 'percent', charge_value = 50
		where property_id = ? and policy_type = 'cancellation'`, prop.ID); err != nil {
		t.Fatal(err)
	}
	stay, err := ledger.CreateStay(ctx, &prop, nil, ledger.CreateStayInput{
		StayType: models.StayDayUse, UnitTypeID: unitType.ID, UnitID: &unit.ID, RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate, StartTime: "10:00", Hours: 4, Adults: 2, GuestName: "Day guest",
		OverrideTotal: new(numeric.MustParse("100.00")),
	})
	if err != nil {
		t.Fatal(err)
	}
	cancel, err := ledger.CancelStay(ctx, &prop, nil, stay.ID, ledger.StaffCancelInput{})
	if err != nil || cancel.Fee.String() != "50.00" || cancel.Stay.UnitID == nil || *cancel.Stay.UnitID != unit.ID {
		t.Fatalf("day-use cancellation failed: %+v, %v", cancel, err)
	}
	reinstated, err := ledger.TransitionStayStatus(ctx, &prop, nil, stay.ID, models.StayConfirmed)
	if err != nil || reinstated.DayUseAmount.String() != "100.00" || reinstated.CancelledAt != nil {
		t.Fatalf("day-use reinstatement failed: %+v, %v", reinstated, err)
	}
	client.AssertDatabaseCount("stay_nights", 0)
}
