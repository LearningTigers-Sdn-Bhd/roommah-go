package inventory_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/actions/inventory"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestRateQuotePerUnitOccupancyAndLongStayDiscountsMatchEstatell(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	ut, _ := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{
		Name: "Deluxe", MaxAdults: 5, MaxChildren: 2, BaseOccupancy: 2,
	})
	plan, err := inventory.CreateRatePlan(client.Context(), &prop, &owner, inventory.RatePlanInput{
		Name: "Basic", PricingBasis: models.PricingPerUnit,
		ExtraAdultAmount: numeric.MustParse("40.00"), ExtraChildAmount: numeric.MustParse("25.00"),
		UnitTypeIDs: []int64{ut.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	d1 := date.Date{Year: 2026, Month: 11, Day: 2}
	d2 := date.Date{Year: 2026, Month: 11, Day: 3}
	d3 := date.Date{Year: 2026, Month: 11, Day: 4}
	err = inventory.SaveDailyRates(client.Context(), &prop, &owner, plan.ID, ut.ID, []inventory.DailyRateEntry{
		{Date: d1, Amount: new(numeric.MustParse("200.00")), OccupancyPrices: map[int]numeric.Decimal{3: numeric.MustParse("280.00")}},
		{Date: d2, Amount: new(numeric.MustParse("250.00"))},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Estatell RateQuoteServiceTest: 200 + 250 = 450.00
	q, err := inventory.QuoteStay(client.Context(), plan, ut, d1, d3, 2, 0)
	if err != nil || q.Total.String() != "450.00" {
		t.Fatalf("want 450.00, got %s (err=%v)", q.Total, err)
	}

	// Extra adult + flat child: occupancy price 280 for 3 adults + 25 child = 305.00; 5 adults = 200 + 3*40 = 320.00
	qOcc, err := inventory.QuoteStay(client.Context(), plan, ut, d1, d2, 3, 1)
	if err != nil || qOcc.Total.String() != "305.00" {
		t.Fatalf("want 305.00, got %s (err=%v)", qOcc.Total, err)
	}
	q5, err := inventory.QuoteStay(client.Context(), plan, ut, d1, d2, 5, 0)
	if err != nil || q5.Total.String() != "320.00" {
		t.Fatalf("want 320.00, got %s (err=%v)", q5.Total, err)
	}

	// Estatell RateQuoteServiceTest: 3 nights @ 200.00, 20% LOS discount from night 2 -> 200 + 160 + 160 = 520.00 (discount 80.00)
	_ = inventory.SaveDailyRates(client.Context(), &prop, &owner, plan.ID, ut.ID, []inventory.DailyRateEntry{
		{Date: d1, Amount: new(numeric.MustParse("200.00"))},
		{Date: d2, Amount: new(numeric.MustParse("200.00"))},
		{Date: d3, Amount: new(numeric.MustParse("200.00"))},
	})
	_, err = inventory.SaveStayDiscounts(client.Context(), &prop, &owner, plan.ID, []inventory.StayDiscountInput{
		{MinNights: 3, DiscountType: models.StayDiscountPercent, Value: numeric.MustParse("20.00"), FromNight: 2},
	})
	if err != nil {
		t.Fatal(err)
	}

	qLos, err := inventory.QuoteStay(client.Context(), plan, ut, d1, d3.AddDays(1), 2, 0)
	if err != nil || qLos.Total.String() != "520.00" || qLos.DiscountAmount.String() != "80.00" {
		t.Fatalf("want total 520.00 discount 80.00, got total=%s disc=%s (err=%v)", qLos.Total, qLos.DiscountAmount, err)
	}
	if qLos.Nights[0].DiscountAmount.String() != "0.00" || qLos.Nights[1].DiscountAmount.String() != "40.00" {
		t.Fatalf("unexpected per-night discount split: %+v", qLos.Nights)
	}
}

func TestRestrictionsExtendRatesArchiveGuardAndCalendar(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	ut, _ := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{Name: "Studio", MaxAdults: 2, BaseOccupancy: 2})
	plan, _ := inventory.CreateRatePlan(client.Context(), &prop, &owner, inventory.RatePlanInput{Name: "Standard", UnitTypeIDs: []int64{ut.ID}})

	// Last active plan for unit type cannot be archived.
	client.ActingAs(&owner).From("/p/"+prop.Code+"/rates/plans").Post("/p/"+prop.Code+"/rates/plans/"+fixtures.Itoa(plan.ID)+"/archives", nil).
		AssertInvalid("plan")

	// Save rate with restrictions via HTTP and verify restriction checks.
	d1 := prop.BusinessDate
	client.ActingAs(&owner).PutJSON("/p/"+prop.Code+"/rates/calendar", map[string]any{
		"rate_plan_id": plan.ID, "unit_type_id": ut.ID,
		"from": d1.String(), "to": d1.AddDays(2).String(),
		"amount": "220.00", "min_stay": 3, "stop_sell": true,
	}).AssertRedirect("/p/" + prop.Code + "/rates/calendar")

	violations, err := inventory.CheckRestrictions(client.Context(), plan.ID, ut.ID, d1, d1.AddDays(2))
	if err != nil || len(violations) < 2 {
		t.Fatalf("expected stop_sell and min_stay violations, got %+v (err=%v)", violations, err)
	}

	// Extend 12 months copies amount + min_stay but NOT stop_sell.
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/rates/plans/"+fixtures.Itoa(plan.ID)+"/extensions", nil).
		AssertRedirect("/p/" + prop.Code + "/rates/calendar")

	extendedDay, err := model.Query[models.DailyRate]().
		WhereEq("rate_plan_id", plan.ID).
		WhereEq("unit_type_id", ut.ID).
		WhereEq("date", d1.AddDays(3)).
		First(client.Context())
	if err != nil || extendedDay.Amount == nil || extendedDay.Amount.String() != "220.00" || extendedDay.StopSell {
		t.Fatalf("expected extended rate 220.00 without stop_sell, got %+v (err=%v)", extendedDay, err)
	}

	// Calendar renders with groups and dates.
	client.ActingAs(&owner).Get("/p/" + prop.Code + "/rates/calendar").AssertOK().AssertInertia("Rates/Calendar").
		AssertInertiaMatches(func(p *webtest.JSON) {
			p.Count("calendar.groups", 1).Count("calendar.dates", 14).Etc()
		})
}

func TestRateRoutesEnforcePermissionsAndCrossPropertyIsolation(t *testing.T) {
	client := tests.New(t)
	propA := client.Create(factories.Property)
	propB := client.Create(factories.Property)
	ownerA := fixtures.CreateStaffWithRole(t, client, propA, models.RoleOwner)
	ownerB := fixtures.CreateStaffWithRole(t, client, propB, models.RoleOwner)
	cleanerA := fixtures.CreateStaffWithRole(t, client, propA, models.RoleCleaning)
	opsA := fixtures.CreateStaffWithRole(t, client, propA, models.RoleOperations)

	utB, _ := inventory.CreateUnitType(client.Context(), &propB, &ownerB, inventory.UnitTypeInput{Name: "B", MaxAdults: 2, BaseOccupancy: 2})
	planB, _ := inventory.CreateRatePlan(client.Context(), &propB, &ownerB, inventory.RatePlanInput{Name: "B Plan", UnitTypeIDs: []int64{utB.ID}})

	// Missing permission -> 403.
	client.ActingAs(&cleanerA).Get("/p/" + propA.Code + "/rates/plans").AssertStatus(403)
	client.ActingAs(&cleanerA).Get("/p/" + propA.Code + "/rates/calendar").AssertStatus(403)
	client.ActingAs(&opsA).PostJSON("/p/"+propA.Code+"/rates/plans", map[string]any{"name": "X"}).AssertStatus(403)
	client.ActingAs(&opsA).PutJSON("/p/"+propA.Code+"/rates/calendar", map[string]any{}).AssertStatus(403)
	client.ActingAs(&opsA).Post("/p/"+propA.Code+"/rates/plans/"+fixtures.Itoa(planB.ID)+"/extensions", nil).AssertStatus(403)
	client.ActingAs(&opsA).PutJSON("/p/"+propA.Code+"/rates/plans/"+fixtures.Itoa(planB.ID)+"/discounts", map[string]any{}).AssertStatus(403)

	// Cross-property IDs -> 404.
	client.ActingAs(&ownerA).PutJSON("/p/"+propA.Code+"/rates/plans/"+fixtures.Itoa(planB.ID), map[string]any{"name": "Hack"}).AssertNotFound()
	client.ActingAs(&ownerA).Post("/p/"+propA.Code+"/rates/plans/"+fixtures.Itoa(planB.ID)+"/archives", nil).AssertNotFound()
	client.ActingAs(&ownerA).PutJSON("/p/"+propA.Code+"/rates/plans/"+fixtures.Itoa(planB.ID)+"/discounts", map[string]any{"discounts": []any{}}).AssertNotFound()
	client.ActingAs(&ownerA).Post("/p/"+propA.Code+"/rates/plans/"+fixtures.Itoa(planB.ID)+"/extensions", nil).AssertNotFound()
}
