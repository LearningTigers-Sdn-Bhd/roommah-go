package meals_test

import (
	"encoding/csv"
	"fmt"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/core"
	"app/actions/inventory"
	"app/actions/reports"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

type mealReportWorld struct {
	prop      models.Property
	manager   models.User
	breakfast models.MealPeriod
	dinner    models.MealPeriod
	plan      models.RatePlan
	unitType  models.UnitType
	unit      models.Unit
	guest     models.Guest
}

func setupMealReportWorld(t *testing.T, client *laraveltest.Client) mealReportWorld {
	t.Helper()
	prop := client.Create(factories.Property.State(func(_ *factory.Faker, p *models.Property) {
		p.BusinessDate = d(2026, 10, 10)
	}))
	if _, err := core.EnsurePropertySettings(client.Context(), prop.ID); err != nil {
		t.Fatal(err)
	}
	manager := fixtures.CreateStaffWithRole(t, client, prop, models.RoleManager)
	ut := client.Create(factories.UnitType.For("property", prop))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	guest := client.Create(factories.Guest.For("property", prop))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))
	breakfast := client.Create(factories.MealPeriod.For("property", prop).State(func(_ *factory.Faker, p *models.MealPeriod) {
		p.Name, p.StartsAt, p.EndsAt, p.Active = "Breakfast", "07:00", "10:00", true
	}))
	dinner := client.Create(factories.MealPeriod.For("property", prop).State(func(_ *factory.Faker, p *models.MealPeriod) {
		p.Name, p.StartsAt, p.EndsAt, p.Active = "Dinner", "19:00", "20:00", true
	}))
	if err := access.SeedCatalogues(client.Context(), &prop); err != nil {
		t.Fatal(err)
	}
	breakfastItem, err := access.CreateChargeItem(client.Context(), &prop, &manager, access.ChargeItemInput{
		Name:         "Breakfast",
		Code:         "BFST",
		Category:     models.CatFee,
		ChargingUnit: models.ChargingPerGuestNight,
		Active:       true,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Include Breakfast twice to prove one period never counts a guest twice.
	if _, err := inventory.SaveRatePlanInclusions(client.Context(), &prop, &manager, plan.ID, []inventory.InclusionInput{
		{
			ChargeItemID: breakfastItem.ID, MealPeriodID: new(dinner.ID), ChargingUnit: models.ChargingPerGuestNight,
			Quantity: 1, AllocatedAmount: numeric.MustParse("30.00"),
			StartsOn: models.InclusionStartArrivalDay, EndsOn: models.InclusionEndNightBeforeDeparture,
		},
		{
			ChargeItemID: breakfastItem.ID, MealPeriodID: new(breakfast.ID), ChargingUnit: models.ChargingPerGuestNight,
			Quantity: 1, AllocatedAmount: numeric.MustParse("25.00"),
			StartsOn: models.InclusionStartDayAfterArrival, EndsOn: models.InclusionEndDepartureDay,
		},
		{
			ChargeItemID: breakfastItem.ID, MealPeriodID: new(breakfast.ID), ChargingUnit: models.ChargingPerGuestNight,
			Quantity: 1, AllocatedAmount: numeric.MustParse("25.00"),
			StartsOn: models.InclusionStartDayAfterArrival, EndsOn: models.InclusionEndDepartureDay,
		},
	}); err != nil {
		t.Fatal(err)
	}
	return mealReportWorld{
		prop: prop, manager: manager, breakfast: breakfast, dinner: dinner,
		plan: plan, unitType: ut, unit: unit, guest: guest,
	}
}

func (w mealReportWorld) addStay(client *laraveltest.Client, status models.StayStatus, arrival, departure date.Date, adults, children int) models.Stay {
	return client.Create(factories.Stay.
		For("property", w.prop).
		For("guest", w.guest).
		For("unit_type", w.unitType).
		For("unit", w.unit).
		For("rate_plan", w.plan).
		State(func(_ *factory.Faker, s *models.Stay) {
			s.Status = status
			s.ArrivalDate = arrival
			s.DepartureDate = departure
			s.Adults = adults
			s.Children = children
		}))
}

func (w mealReportWorld) seedEstatellDataset(client *laraveltest.Client) {
	w.addStay(client, models.StayCheckedOut, d(2026, 10, 8), d(2026, 10, 10), 2, 1)
	w.addStay(client, models.StayConfirmed, d(2026, 10, 10), d(2026, 10, 12), 1, 0)
	w.addStay(client, models.StayCancelled, d(2026, 10, 9), d(2026, 10, 11), 5, 5)
	w.addStay(client, models.StayNoShow, d(2026, 10, 9), d(2026, 10, 11), 5, 5)
}

func TestMealCountsReportPermissionsScopingAndPresets(t *testing.T) {
	client := tests.New(t)
	w := setupMealReportWorld(t, client)
	w.seedEstatellDataset(client)
	ops := fixtures.CreateStaffWithRole(t, client, w.prop, models.RoleOperations)
	other := client.Create(factories.Property)

	base := "/p/" + w.prop.Code + "/reports/meal-counts"
	client.ActingAs(&ops).Get(base).AssertForbidden()
	client.ActingAs(&w.manager).Get("/p/" + other.Code + "/reports/meal-counts").AssertNotFound()

	client.ActingAs(&w.manager).
		Get(base+"?from=2026-10-09&to=2026-10-10").
		AssertOK().
		AssertInertia("Reports/Show").
		AssertProp("presets.0.key", "today").
		AssertProp("presets.1.key", "tomorrow").
		AssertProp("presets.2.key", "next-7-days").
		AssertProp("presets.3.key", "this-week").
		AssertProp("presets.4.key", "next-week").
		AssertProp("result.report.days", 31)

	// Range of 32 days is refused; 31 days is accepted.
	client.ActingAs(&w.manager).
		Get(base + "?from=2026-10-01&to=2026-11-01").
		AssertInvalid("from")
	client.ActingAs(&w.manager).
		Get(base + "?from=2026-10-01&to=2026-10-31").
		AssertOK()
}

func TestMealCountsReportRowsTotalsAndStatuses(t *testing.T) {
	client := tests.New(t)
	w := setupMealReportWorld(t, client)
	w.seedEstatellDataset(client)
	report, ok := reports.Find(reports.MealCountsKey)
	if !ok {
		t.Fatal("meal-counts report not registered")
	}

	// Oct 9-10: 4 rows in date then meal-start order, deduplicated breakfast.
	res, err := reports.Build(client.Context(), &w.prop, report, reports.Filters{From: d(2026, 10, 9), To: d(2026, 10, 10)})
	if err != nil {
		t.Fatal(err)
	}
	wantRows := [][]string{
		{"2026-10-09", "Breakfast", "2", "1", "3"},
		{"2026-10-09", "Dinner", "2", "1", "3"},
		{"2026-10-10", "Breakfast", "2", "1", "3"},
		{"2026-10-10", "Dinner", "1", "0", "1"},
	}
	if len(res.Sections[0].Rows) != len(wantRows) {
		t.Fatalf("got %d rows: %v", len(res.Sections[0].Rows), res.Sections[0].Rows)
	}
	for i := range wantRows {
		if !slices.Equal(res.Sections[0].Rows[i], wantRows[i]) {
			t.Fatalf("row %d: got %v, want %v", i, res.Sections[0].Rows[i], wantRows[i])
		}
	}

	// Oct 8: checked-out stay counts on past dates; cancelled/no-show excluded.
	past, err := reports.Build(client.Context(), &w.prop, report, reports.Filters{From: d(2026, 10, 8), To: d(2026, 10, 8)})
	if err != nil {
		t.Fatal(err)
	}
	if len(past.Sections[0].Rows) != 1 || !slices.Equal(past.Sections[0].Rows[0], []string{"2026-10-08", "Dinner", "2", "1", "3"}) {
		t.Fatalf("unexpected Oct 8 rows: %v", past.Sections[0].Rows)
	}

	// Oct 9-12: future dates counted, 7 rows, totals 10 adults / 3 children / 13 total.
	future, err := reports.Build(client.Context(), &w.prop, report, reports.Filters{From: d(2026, 10, 9), To: d(2026, 10, 12)})
	if err != nil {
		t.Fatal(err)
	}
	if len(future.Sections[0].Rows) != 7 {
		t.Fatalf("expected 7 rows for Oct 9-12, got %d: %v", len(future.Sections[0].Rows), future.Sections[0].Rows)
	}
	if !slices.Equal(future.Sections[0].Totals, []string{"Total", "", "10", "3", "13"}) {
		t.Fatalf("unexpected Oct 9-12 totals: %v", future.Sections[0].Totals)
	}
}

func TestMealCountsReportEmptyStatesAndExports(t *testing.T) {
	client := tests.New(t)
	w := setupMealReportWorld(t, client)
	w.seedEstatellDataset(client)

	// Another property sees none of these meals and is told no rate plan includes meals.
	other := client.Create(factories.Property)
	otherManager := fixtures.CreateStaffWithRole(t, client, other, models.RoleManager)
	client.ActingAs(&otherManager).
		Get("/p/"+other.Code+"/reports/meal-counts?from=2026-10-08&to=2026-10-12").
		AssertOK().
		AssertProp("result.sections.0.emptyMessage", "No rate plan includes meals. Add a meal to a rate plan to see the guests to feed.").
		AssertProp("result.sections.0.totals.4", "0")

	// Export CSV and PDF with selected row_keys carry only those rows and totals 4, 2, 6.
	selectedKeys := []string{
		fmt.Sprintf("2026-10-09:%d", w.dinner.ID),
		fmt.Sprintf("2026-10-10:%d", w.breakfast.ID),
	}
	exportURL := "/p/" + w.prop.Code + "/reports/meal-counts/export"
	csvResp := client.ActingAs(&w.manager).PostJSON(exportURL, map[string]any{
		"from": "2026-10-09", "to": "2026-10-10", "format": "csv", "row_keys": selectedKeys,
	}).AssertOK()
	records, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(csvResp.Body, "\xef\xbb\xbf"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 4 ||
		!slices.Equal(records[0], []string{"Date", "Meal", "Adults", "Children", "Total"}) ||
		!slices.Equal(records[1], []string{"2026-10-09", "Dinner", "2", "1", "3"}) ||
		!slices.Equal(records[3], []string{"Total", "", "4", "2", "6"}) {
		t.Fatalf("unexpected CSV records: %v", records)
	}

	pdfResp := client.ActingAs(&w.manager).PostJSON(exportURL, map[string]any{
		"from": "2026-10-09", "to": "2026-10-10", "format": "pdf", "row_keys": selectedKeys,
	}).AssertOK()
	if !strings.HasPrefix(pdfResp.Body, "%PDF-") {
		t.Fatal("expected PDF response")
	}
}

func TestMealCountsTimeTrimmingAndDayUseExclusion(t *testing.T) {
	breakfast := models.MealPeriod{ID: 1, Name: "Breakfast", StartsAt: "07:00", EndsAt: "10:00", Active: false}
	dinner := models.MealPeriod{ID: 2, Name: "Dinner", StartsAt: "19:00", EndsAt: "20:00", Active: true}
	periods := []models.MealPeriod{breakfast, dinner}
	inclusions := []models.MealInclusion{
		core.NewMealInclusion(dinner, models.InclusionStartArrivalDay, models.InclusionEndNightBeforeDeparture),
		core.NewMealInclusion(breakfast, models.InclusionStartDayAfterArrival, models.InclusionEndDepartureDay),
	}

	// Late arrival 20:30 and early departure 06:30: untrimmed keeps both (including inactive breakfast); trimmed drops both.
	lateAndEarly := []core.StayMealInput{{
		Status:        models.StayConfirmed,
		ArrivalDate:   d(2026, 10, 11),
		DepartureDate: d(2026, 10, 12),
		Adults:        2,
		ArrivalTime:   new("20:30:00"),
		DepartureTime: new("06:30:00"),
		Inclusions:    inclusions,
	}}
	untrimmed := core.AggregateMealCounts(lateAndEarly, periods, d(2026, 10, 11), d(2026, 10, 12), false)
	if len(untrimmed) != 2 {
		t.Fatalf("expected 2 untrimmed meals (including inactive breakfast), got %+v", untrimmed)
	}
	trimmed := core.AggregateMealCounts(lateAndEarly, periods, d(2026, 10, 11), d(2026, 10, 12), true)
	if len(trimmed) != 0 {
		t.Fatalf("expected 0 trimmed meals, got %+v", trimmed)
	}

	// Day-use stay is excluded even when its rate plan includes breakfast.
	bfastAllDays := []models.MealInclusion{
		core.NewMealInclusion(breakfast, models.InclusionStartArrivalDay, models.InclusionEndDepartureDay),
	}
	withDayUse := []core.StayMealInput{
		{Status: models.StayConfirmed, ArrivalDate: d(2026, 10, 10), DepartureDate: d(2026, 10, 11), Adults: 2, Inclusions: bfastAllDays},
		{Status: models.StayConfirmed, IsDayUse: true, ArrivalDate: d(2026, 10, 10), DepartureDate: d(2026, 10, 10), Adults: 3, Inclusions: bfastAllDays},
	}
	counts := core.AggregateMealCounts(withDayUse, periods, d(2026, 10, 10), d(2026, 10, 10), false)
	if len(counts) != 1 || counts[0].MealPeriodName != "Breakfast" || counts[0].Adults != 2 || counts[0].Guests != 2 {
		t.Fatalf("expected only overnight stay (2 adults) to count, got %+v", counts)
	}
}

func TestMealCountsReportExcludesDayUseStaysFromDatabase(t *testing.T) {
	client := tests.New(t)
	w := setupMealReportWorld(t, client)
	w.addStay(client, models.StayConfirmed, d(2026, 10, 10), d(2026, 10, 11), 2, 0)
	dayUseAmt := numeric.MustParse("120.00")
	client.Create(factories.Stay.
		For("property", w.prop).For("guest", w.guest).For("unit_type", w.unitType).For("unit", w.unit).For("rate_plan", w.plan).
		State(func(_ *factory.Faker, s *models.Stay) {
			s.StayType = models.StayDayUse
			s.Status = models.StayConfirmed
			s.ArrivalDate = d(2026, 10, 10)
			s.DepartureDate = d(2026, 10, 10)
			s.DayUseStart = new(600)
			s.DayUseEnd = new(840)
			s.DayUseAmount = &dayUseAmt
			s.Adults = 4
		}))

	report, _ := reports.Find(reports.MealCountsKey)
	res, err := reports.Build(client.Context(), &w.prop, report, reports.Filters{From: d(2026, 10, 10), To: d(2026, 10, 11)})
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"2026-10-10", "Dinner", "2", "0", "2"},
		{"2026-10-11", "Breakfast", "2", "0", "2"},
	}
	if len(res.Sections[0].Rows) != len(want) {
		t.Fatalf("expected %d rows (excluding day use), got %v", len(want), res.Sections[0].Rows)
	}
	for i := range want {
		if !slices.Equal(res.Sections[0].Rows[i], want[i]) {
			t.Fatalf("row %d: got %v, want %v", i, res.Sections[0].Rows[i], want[i])
		}
	}
}
