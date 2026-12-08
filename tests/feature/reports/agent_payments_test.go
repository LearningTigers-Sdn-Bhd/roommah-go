package reports_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestAgentPaymentsReportOrderingAndRelease(t *testing.T) {
	client, fx, company := setupAgentReport(t)
	path := "/p/" + fx.Prop.Code + "/reports/agent-payments"
	later := reportAgentBooking(t, client, fx, company, "2027-01-03", "2026-10-29", fx.UnitA)
	late := reportAgentBooking(t, client, fx, company, "2026-12-20", "2026-10-13", fx.UnitA, fx.UnitB)
	firstDue := reportAgentBooking(t, client, fx, company, "2026-12-27", "2026-10-17", fx.UnitA)
	payAgentDeposit(t, client, fx, late, "300.00")
	client.Get(path).AssertInertia("Reports/AgentPayments").
		AssertProp("rows.0.groupId", late.ID).AssertProp("rows.0.status.label", "Overdue").
		AssertProp("rows.0.amount", "200.00").AssertProp("rows.0.canRelease", true).
		AssertProp("rows.1.groupId", firstDue.ID).AssertProp("rows.2.groupId", later.ID).AssertProp("total", "1200.00")

	release := fmt.Sprintf("%s/%d/releases", path, late.ID)
	reason := map[string]any{"reason": "Deposit 50% not paid by the due time"}
	client.PostJSON(release, map[string]any{"reason": " "}).AssertInvalid("reason")
	finance := fixtures.CreateStaffWithRole(t, client, fx.Prop, models.RoleFinance)
	client.ActingAs(&finance).Get(path).AssertInertia("Reports/AgentPayments").AssertProp("canRelease", false)
	client.ActingAs(&finance).PostJSON(release, reason).AssertForbidden()
	other := client.Create(factories.Property)
	otherGroup := models.StayGroup{PropertyID: other.ID, BookerID: client.Create(factories.Guest.For("property", other)).ID,
		BillingMode: models.BillingEachPays, Reference: "Other"}
	if err := model.Create(client.Context(), &otherGroup); err != nil {
		t.Fatal(err)
	}
	client.PostJSON(fmt.Sprintf("%s/%d/releases", path, otherGroup.ID), reason).AssertNotFound()
	client.PostJSON(fmt.Sprintf("%s/%d/releases", path, firstDue.ID), reason).AssertInvalid("release")
	client.PostJSON(release, reason).AssertRedirect(path)
	count, err := db.SelectOne[int](client.Context(), "select count(*) from stays where property_id = ? and stay_group_id = ? and status = 'cancelled' and unit_id is null", fx.Prop.ID, late.ID)
	if err != nil || count != 2 {
		t.Fatalf("released %d units, error %v", count, err)
	}
	client.Get(path).AssertInertia("Reports/AgentPayments").AssertProp("rows.0.groupId", firstDue.ID)
	client.AssertDatabaseMissing("folio_lines", db.Values{"description": "Cancellation fee"})
	if csv := client.Get(path + ".csv").AssertOK(); !strings.Contains(csv.Body, "Amount due (MYR)") || !strings.Contains(csv.Body, firstDue.Reference) {
		t.Fatalf("unexpected agent payments CSV %q", csv.Body)
	}
	if pdf := client.Get(path + ".pdf").AssertOK(); !strings.HasPrefix(pdf.Body, "%PDF-") {
		t.Fatal("agent payments PDF did not contain a PDF document")
	}
}

func TestAgentPaymentsReportKeepsCompletedOpenBalances(t *testing.T) {
	client, fx, company := setupAgentReport(t)
	ctx := client.Context()
	path := "/p/" + fx.Prop.Code + "/reports/agent-payments"
	group := reportAgentBooking(t, client, fx, company, "2026-12-20", "2026-10-13", fx.UnitA, fx.UnitB)
	stays, err := model.Query[models.Stay]().WhereEq("property_id", fx.Prop.ID).WhereEq("stay_group_id", group.ID).OrderBy("id").Get(ctx)
	if err != nil || len(stays) != 2 {
		t.Fatalf("expected two stays, got %d (%v)", len(stays), err)
	}
	changeAgentReportState(t, client, "update stays set status = 'checked_in' where property_id = ? and id = ?", fx.Prop.ID, stays[0].ID)
	client.PostJSON(fmt.Sprintf("%s/%d/releases", path, group.ID), map[string]any{
		"reason": "Deposit 50% not paid by the due time",
	}).AssertRedirect(path)
	client.AssertDatabaseHas("stays", db.Values{"id": stays[0].ID, "status": "checked_in"})
	client.AssertDatabaseHas("stays", db.Values{"id": stays[1].ID, "status": "cancelled"})
	client.Get(path).AssertInertia("Reports/AgentPayments").AssertProp("rows.0.canRelease", false)
	changeAgentReportState(t, client, "update stays set status = 'checked_out' where property_id = ? and id = ?", fx.Prop.ID, stays[0].ID)
	changeAgentReportState(t, client, `
		insert into folio_lines(folio_id, kind, description, quantity, unit_amount, amount, service_date, posting_date, idempotency_key)
		select f.id, 'charge', 'Unit nights', 2, 500.00, 1000.00, p.business_date, p.business_date, 'agent-completed:' || f.id
		from folios f join properties p on p.id = f.property_id where f.property_id = ? and f.master_stay_group_id = ?
	`, fx.Prop.ID, group.ID)
	client.Get(path).AssertInertia("Reports/AgentPayments").
		AssertProp("rows.0.stayEnded", true).AssertProp("rows.0.canRelease", false).AssertProp("rows.0.amount", "500.00")
	changeAgentReportState(t, client, "update companies set direct_bill_enabled = true where property_id = ? and id = ?", fx.Prop.ID, company.ID)
	client.Get(path).AssertInertia("Reports/AgentPayments").AssertProp("total", "0.00")
	changeAgentReportState(t, client, "update companies set direct_bill_enabled = false where property_id = ? and id = ?", fx.Prop.ID, company.ID)
	changeAgentReportState(t, client, "update folios set status = 'closed', closed_at = now() where property_id = ? and master_stay_group_id = ?", fx.Prop.ID, group.ID)
	client.Get(path).AssertInertia("Reports/AgentPayments").AssertProp("total", "0.00")
}

func setupAgentReport(t *testing.T) (*laraveltest.Client, fixtures.StayFixture, models.Company) {
	t.Helper()
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	client.TravelTo(time.Date(2026, 10, 14, 12, 0, 0, 0, time.UTC))
	changeAgentReportState(t, client, "update taxes set enabled = false where property_id = ?", fx.Prop.ID)
	fx.Plan.NightlyRate = numeric.MustParse("500.00")
	if err := model.Save(client.Context(), &fx.Plan); err != nil {
		t.Fatal(err)
	}
	company := models.Company{PropertyID: fx.Prop.ID, Name: "Agent", Type: models.CompanyTravelAgent,
		Status: models.CompanyActive, PaymentScheduleEnabled: true}
	if err := model.Create(client.Context(), &company); err != nil {
		t.Fatal(err)
	}
	policy := models.BookingCancellationPolicy{PropertyID: fx.Prop.ID, Mode: models.BookingCancellationFixed,
		Basis: models.BookingCancellationWholeStay, Active: true}
	if err := model.Create(client.Context(), &policy); err != nil {
		t.Fatal(err)
	}
	step := models.BookingCancellationStep{PolicyID: policy.ID, DaysBefore: 0, Value: numeric.MustParse("0.00")}
	if err := model.Create(client.Context(), &step); err != nil {
		t.Fatal(err)
	}
	return client.ActingAs(&fx.User), fx, company
}

func reportAgentBooking(t *testing.T, client *laraveltest.Client, fx fixtures.StayFixture, company models.Company, arrival, deadline string, units ...models.Unit) models.StayGroup {
	t.Helper()
	first, err := date.Parse(arrival)
	if err != nil {
		t.Fatal(err)
	}
	booker := client.Create(factories.Guest.For("property", fx.Prop))
	input := ledger.CreateStayGroupInput{BookerID: booker.ID, CompanyID: &company.ID, BillingMode: models.BillingMasterPays}
	for i, unit := range units {
		guest := booker
		if i > 0 {
			guest = client.Create(factories.Guest.For("property", fx.Prop))
		}
		input.Units = append(input.Units, ledger.CreateStayInput{
			UnitID: &unit.ID, UnitTypeID: fx.UnitType.ID, RatePlanID: fx.Plan.ID, GuestID: &guest.ID,
			ArrivalDate: first, DepartureDate: first.AddDays(2 / len(units)), Adults: 2,
		})
	}
	group, err := ledger.CreateStayGroup(client.Context(), &fx.Prop, &fx.User, input)
	if err != nil {
		t.Fatal(err)
	}
	due, err := time.Parse("2006-01-02", deadline)
	if err != nil {
		t.Fatal(err)
	}
	changeAgentReportState(t, client, "update stay_groups set deposit_due_at = ? where property_id = ? and id = ?", due, fx.Prop.ID, group.ID)
	return group
}

func payAgentDeposit(t *testing.T, client *laraveltest.Client, fx fixtures.StayFixture, group models.StayGroup, amount string) {
	t.Helper()
	base := fmt.Sprintf("/p/%s/stay-groups/%d/folios", fx.Prop.Code, group.ID)
	folio, err := model.Query[models.Folio]().WhereEq("property_id", fx.Prop.ID).WhereEq("master_stay_group_id", group.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON(fmt.Sprintf("%s/%d/payments", base, folio.ID), map[string]any{
		"amount": amount, "purpose": "advance", "idempotency_key": "agent-report-deposit",
	}).AssertRedirect(base)
}

func changeAgentReportState(t *testing.T, client *laraveltest.Client, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(client.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
}
