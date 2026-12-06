package reports_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/actions/reports"
	"app/tests"
	"app/tests/fixtures"
)

func TestPropertyReportCatalogQueries(t *testing.T) {
	client := tests.New(t)
	property, _, _, _ := fixtures.SeedUnitOwnerWorld(t, client)
	for _, report := range reports.Catalog() {
		t.Run(report.Key, func(t *testing.T) {
			result, err := reports.Build(client.Context(), &property, report, reports.Filters{
				From: property.BusinessDate, To: property.BusinessDate,
			})
			if report.Key == "night-audit-packet" && db.IsNotFound(err) {
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Sections) == 0 || len(result.Sections[0].Columns) == 0 {
				t.Fatal("expected at least one table")
			}
		})
	}
}

func TestArrivalsPageIncludesOnlyRequestedPropertyAndDate(t *testing.T) {
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	other := fixtures.CreateStayFixture(client)
	first := fx.Prop.BusinessDate.AddDays(5)
	stay := fixtures.CreateBookedStay(t, fx, first, first.AddDays(2), client)
	later := fixtures.CreateBookedStay(t, fx, first.AddDays(3), first.AddDays(5), client)
	foreign := fixtures.CreateBookedStay(t, other, first, first.AddDays(1), client)

	path := "/p/" + fx.Prop.Code + "/reports/arrivals?from=" + first.String()
	page := client.ActingAs(&fx.User).Get(path).AssertOK().AssertInertia("Reports/Show")
	if !strings.Contains(page.Body, stay.Reference) || strings.Contains(page.Body, later.Reference) ||
		strings.Contains(page.Body, other.Prop.Code) || (foreign.Reference != stay.Reference && strings.Contains(page.Body, foreign.Reference)) {
		t.Fatal("arrivals page included a stay outside the requested property or date")
	}
}

func TestForecastSumsNightAmountsBeforeComputingRates(t *testing.T) {
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	first := fx.Prop.BusinessDate.AddDays(5)
	fixtures.CreateBookedStay(t, fx, first, first.AddDays(2), client)
	report, _ := reports.Find("history-forecast")
	result, err := reports.Build(client.Context(), &fx.Prop, report, reports.Filters{From: first, To: first.AddDays(2)})
	if err != nil {
		t.Fatal(err)
	}
	total := result.Sections[0].Totals
	if total[2] != "6" || total[3] != "2" || total[5] != "33.33" ||
		total[6] != "300.00" || total[7] != "100.00" || total[8] != "600.00" {
		t.Fatalf("unexpected forecast totals: %v", total)
	}
	points := result.Charts[3].Points
	if len(points) != 3 || points[0].Basis != "Forecast" || points[0].Value.Round(2).String() != "300.00" || points[2].Value.Sign() != 0 {
		t.Fatalf("unexpected room revenue chart points: %v", points)
	}
}

func TestNightAuditPacketIncludesClosedRunDetailsAndExceptions(t *testing.T) {
	client := tests.New(t)
	p, _, _, _ := fixtures.SeedUnitOwnerWorld(t, client)
	closed := p.BusinessDate.AddDays(-1)
	audit, err := db.SelectOne[int64](client.Context(), `
		with day as (insert into business_dates(property_id,date,status) values(?,?,'closed') returning id)
		insert into night_audits(property_id,business_date_id,status,completed_at)
		select ?,id,'completed',now() from day returning id
	`, p.ID, closed, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), `insert into night_audit_exceptions(property_id,night_audit_id,step,type,message)
		values(?,?,'nightly_charges','missing_rate','Fixture exception')`, p.ID, audit); err != nil {
		t.Fatal(err)
	}
	report, _ := reports.Find("night-audit-packet")
	packet, err := reports.Build(client.Context(), &p, report, reports.Filters{From: closed, To: closed})
	if err != nil {
		t.Fatal(err)
	}
	if len(packet.Sections) != 6 || packet.Sections[0].Rows[0][0] != closed.String() ||
		packet.Sections[4].Rows[0][3] != "Fixture exception" {
		t.Fatalf("unexpected closed audit packet: %+v", packet.Sections)
	}
}
