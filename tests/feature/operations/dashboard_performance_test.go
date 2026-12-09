package operations_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/actions/reports"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestDashboardPerformanceMatchesOccupancyReport(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	seedPerformanceStatistic(t, client, prop, "2026-10-08", 10, 6, "600.00")
	seedPerformanceStatistic(t, client, prop, "2026-10-09", 10, 3, "250.50")
	seedOpenPerformanceNight(t, client, prop, owner)

	report, _ := reports.Find("occupancy")
	result, err := reports.Build(client.Context(), &prop, report, reports.Filters{From: prop.BusinessDate.AddDays(-6), To: prop.BusinessDate})
	if err != nil {
		t.Fatal(err)
	}
	totals := result.Sections[0].Totals
	if totals[2] != "24" || totals[5] != "41.67" || totals[6] != "103.05" || totals[7] != "42.94" {
		t.Fatalf("unexpected occupancy totals %v", totals)
	}
	page := client.ActingAs(&owner).Get("/p/" + prop.Code + "/dashboard?period=7d").AssertInertia("Dashboard/Show")
	page.AssertPropMissing("dashboard").AssertDeferred("performance")
	page.LoadDeferredProps().
		AssertProp("performance.figures.occupancy", totals[5]).
		AssertProp("performance.figures.adr", totals[6]).
		AssertProp("performance.figures.revpar", totals[7]).
		AssertProp("performance.change.adr", nil)
}

func TestDashboardPerformanceTabsAndPeriods(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property, func(p *models.Property) { p.BusinessDate = performanceDate(t, "2026-10-31") })
	owner := client.Create(factories.OwnerOf(prop))
	staff := client.Create(factories.User.State(factories.ForProperty(prop)))
	fixtures.AttachMembership(t, client, prop, staff, fixtures.SeedRoleByDefault(t, client, prop, models.RoleOperations))
	base := "/p/" + prop.Code + "/dashboard"
	seedPerformanceStatistic(t, client, prop, "2026-08-10", 10, 3, "450.00")

	client.Get(base).AssertRedirect("/login")
	client.ActingAs(&staff).Get(base+"?tab=performance").AssertInertia("Dashboard/Show").
		AssertProp("tab", "today").AssertPropMissing("performance").AssertPropMissing("tabs")
	client.ActingAs(&owner).Get(base+"?tab=today").AssertInertia("Dashboard/Show").
		AssertProp("tab", "today").AssertPropMissing("performance")

	page := client.ActingAs(&owner).Get(base + "?month=2026-11").AssertInertia("Dashboard/Show")
	page.AssertProp("tab", "performance").AssertPropMissing("dashboard")
	page.LoadDeferredProps().
		AssertProp("performance.period.from", "2026-10-01").
		AssertProp("performance.period.previousTo", "2026-09-30").
		AssertProp("performance.period.firstMonth", "2026-08").
		AssertProp("performance.period.lastMonth", "2026-09").
		AssertProp("performance.figures.occupancy", nil)
	client.ActingAs(&owner).Get(base+"?month=2026-08").AssertInertia("Dashboard/Show").LoadDeferredProps().
		AssertProp("performance.period.from", "2026-08-01").
		AssertProp("performance.period.to", "2026-08-31").
		AssertProp("performance.period.previousTo", "2026-07-31")
}

func TestDashboardPerformanceComparesPeriodTotals(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	mix := newPerformanceStays(client, prop)
	mix.add(t, "2026-10-10", "2026-10-11", "2026-10-02T12:00:00Z", nil, models.StayCheckedOut)
	if _, err := db.Exec(client.Context(), "update units set archived_at = now() where property_id = ? and id = ?", prop.ID, mix.unit.ID); err != nil {
		t.Fatal(err)
	}
	seedPerformanceStatistic(t, client, prop, "2026-10-10", 10, 5, "500.00")
	base := "/p/" + prop.Code + "/dashboard?period=7d"

	client.ActingAs(&owner).Get(base).AssertInertia("Dashboard/Show").LoadDeferredProps().
		AssertProp("performance.figures.occupancy", "50.00").
		AssertProp("performance.change.occupancy", nil).
		AssertProp("performance.change.adr", nil).
		AssertProp("performance.change.revpar", nil)

	seedPerformanceStatistic(t, client, prop, "2026-10-03", 8, 2, "80.00")
	mix.add(t, "2026-10-03", "2026-10-04", "2026-09-30T12:00:00Z", nil, models.StayCheckedOut)
	client.ActingAs(&owner).Get(base).AssertInertia("Dashboard/Show").LoadDeferredProps().
		AssertProp("performance.change.occupancy", "25.00").
		AssertProp("performance.figures.adr", "100.00").
		AssertProp("performance.change.adr", "150.00").
		AssertProp("performance.change.revpar", "400.00").
		AssertProp("performance.leadTime.average", "8").
		AssertProp("performance.leadTime.previous", "3").
		AssertProp("performance.leadTime.change", "5.00")
}

func TestDashboardPerformanceLeadTime(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	mix := newPerformanceStays(client, prop)
	walkIn := mix.source(t, "Walk-in", models.SourceWalkIn)
	mix.add(t, "2026-10-08", "2026-10-09", "2026-10-05T17:00:00Z", nil, models.StayConfirmed)
	mix.add(t, "2026-10-12", "2026-10-13", "2026-10-12T00:00:00Z", nil, models.StayConfirmed)
	mix.add(t, "2026-10-10", "2026-10-11", "2026-10-11T12:00:00Z", nil, models.StayConfirmed)
	mix.add(t, "2026-10-11", "2026-10-12", "2026-09-01T12:00:00Z", nil, models.StayCheckedIn)
	mix.add(t, "2026-10-12", "2026-10-13", "2026-10-01T12:00:00Z", &walkIn.ID, models.StayConfirmed)
	mix.add(t, "2026-10-09", "2026-10-10", "2026-10-01T12:00:00Z", nil, models.StayCancelled)

	data, err := reports.BuildPerformance(client.Context(), &prop, reports.PerformanceMonth, "")
	if err != nil {
		t.Fatal(err)
	}
	lead := data.LeadTime
	if lead.Units != 4 || lead.Average == nil || lead.Average.String() != "11" {
		t.Fatalf("unexpected leads: %+v", lead)
	}
	for i, share := range []int{50, 25, 0, 25} {
		if lead.Buckets[i].Share != share {
			t.Errorf("bucket %d = %d%%, want %d%%", i, lead.Buckets[i].Share, share)
		}
	}
}

func TestDashboardPerformanceChannelMix(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	mix := newPerformanceStays(client, prop)
	ota := mix.source(t, "Booking.com", models.SourceOTA)
	company := mix.source(t, "Company / Travel agent", models.SourceCompany)
	const booked = "2026-10-01T12:00:00Z"
	mix.add(t, "2026-10-02", "2026-10-04", booked, &ota.ID, models.StayConfirmed)
	mix.add(t, "2026-10-05", "2026-10-06", booked, &ota.ID, models.StayCheckedOut)
	mix.add(t, "2026-10-03", "2026-10-04", booked, nil, models.StayConfirmed)
	mix.add(t, "2026-10-12", "2026-10-14", booked, nil, models.StayConfirmed)
	mix.add(t, "2026-10-07", "2026-10-09", booked, &company.ID, models.StayConfirmed)
	mix.add(t, "2026-10-07", "2026-10-08", booked, &company.ID, models.StayConfirmed)
	mix.add(t, "2026-10-02", "2026-10-06", booked, &ota.ID, models.StayCancelled)
	other := newPerformanceStays(client, client.Create(factories.Property))
	other.add(t, "2026-10-02", "2026-10-06", booked, nil, models.StayConfirmed)

	data, err := reports.BuildPerformance(client.Context(), &prop, reports.PerformanceMonth, "")
	if err != nil {
		t.Fatal(err)
	}
	channels := data.Channels
	if channels.Nights != 8 || channels.Amount.String() != "800.00" || len(channels.BySource) != 3 {
		t.Fatalf("unexpected mix: %+v", channels)
	}
	for i, share := range []int{38, 37, 25} {
		if channels.BySource[i].Share != share {
			t.Errorf("%s = %d%%, want %d%%", channels.BySource[i].Name, channels.BySource[i].Share, share)
		}
	}
}

type performanceStays struct {
	client *laraveltest.Client
	prop   models.Property
	typ    models.UnitType
	unit   models.Unit
	plan   models.RatePlan
}

func newPerformanceStays(client *laraveltest.Client, prop models.Property) performanceStays {
	typ := client.Create(factories.UnitType.For("property", prop))
	return performanceStays{
		client: client, prop: prop, typ: typ,
		unit: client.Create(factories.Unit.For("property", prop).For("unit_type", typ)),
		plan: client.Create(factories.RatePlan.For("property", prop).For("unit_type", typ)),
	}
}

func (s performanceStays) add(t *testing.T, from, to, booked string, source *int64, status models.StayStatus) {
	t.Helper()
	start, end := performanceDate(t, from), performanceDate(t, to)
	stay := s.client.Create(factories.Stay.For("property", s.prop).For("unit_type", s.typ).For("unit", s.unit).
		For("rate_plan", s.plan).For("guest", s.client.Create(factories.Guest.For("property", s.prop))), func(stay *models.Stay) {
		stay.ArrivalDate, stay.DepartureDate = start, end
		stay.Status, stay.BookingSourceID = status, source
	})
	bookedAt, err := time.Parse(time.RFC3339, booked)
	if err != nil {
		t.Fatal(err)
	}
	ctx := s.client.Context()
	if _, err := db.Exec(ctx, "update stays set created_at = ? where property_id = ? and id = ?", bookedAt, s.prop.ID, stay.ID); err != nil {
		t.Fatal(err)
	}
	amount := numeric.MustParse("100.00")
	for d := start; d.Before(end); d = d.AddDays(1) {
		if err := model.Create(ctx, &models.StayNight{StayID: stay.ID, Date: d, RatePlanID: s.plan.ID, Amount: amount, BaseAmount: amount}); err != nil {
			t.Fatal(err)
		}
	}
}

func (s performanceStays) source(t *testing.T, name string, kind models.BookingSourceType) models.BookingSource {
	t.Helper()
	source := models.BookingSource{PropertyID: s.prop.ID, Name: name, Type: kind, IsActive: true}
	if err := model.Create(s.client.Context(), &source); err != nil {
		t.Fatal(err)
	}
	return source
}

func seedOpenPerformanceNight(t *testing.T, client *laraveltest.Client, prop models.Property, owner models.User) {
	t.Helper()
	ctx := client.Context()
	typ := client.Create(factories.UnitType.For("property", prop))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", typ))
	for range 3 {
		client.Create(factories.Unit.For("property", prop).For("unit_type", typ))
	}
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", typ), func(p *models.RatePlan) {
		p.NightlyRate = numeric.MustParse("180.00")
	})
	stay, err := ledger.CreateStay(ctx, &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: typ.ID, UnitID: &unit.ID, RatePlanID: plan.ID, Adults: 1, GuestName: "Test guest",
		ArrivalDate: prop.BusinessDate, DepartureDate: prop.BusinessDate.AddDays(1),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.TransitionStayStatus(ctx, &prop, &owner, stay.ID, models.StayCheckedIn); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.PostNightCharge(ctx, &prop, &owner, stay.ID, &prop.BusinessDate); err != nil {
		t.Fatal(err)
	}
}

func seedPerformanceStatistic(t *testing.T, client *laraveltest.Client, prop models.Property, day string, available, sold int, amount string) {
	t.Helper()
	if err := model.Create(client.Context(), &models.DailyStatistic{
		PropertyID: prop.ID, BusinessDate: performanceDate(t, day), UnitsAvailable: available,
		UnitsSold: sold, RoomRevenue: numeric.MustParse(amount),
	}); err != nil {
		t.Fatal(err)
	}
}

func performanceDate(t *testing.T, value string) date.Date {
	t.Helper()
	d, err := date.Parse(value)
	if err != nil {
		t.Fatal(err)
	}
	return d
}
