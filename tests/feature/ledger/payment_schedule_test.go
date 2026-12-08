package ledger_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/channels"
	"app/models"
	"app/tests/fixtures"
)

func TestAgentPaymentScheduleDeadlines(t *testing.T) {
	cases := []struct {
		arrival string
		percent int
		deposit string
		balance any
	}{
		{"2026-12-20", 50, "2026-10-17 12:00:00+00", "2026-11-20 15:59:59.999999+00"},
		{"2026-11-03", 100, "2026-10-17 12:00:00+00", nil},
		{"2026-10-15", 100, "2026-10-15 07:00:00+00", nil},
		{"2026-10-14", 100, "2026-10-14 12:30:00+00", nil},
	}
	for _, tc := range cases {
		t.Run(tc.arrival, func(t *testing.T) {
			client, f, guest, base := groupBookingFixture(t)
			client.TravelTo(time.Date(2026, 10, 14, 12, 0, 0, 0, time.UTC))
			company := createAgentCompany(t, client, f, false)
			bookAgentGroup(client, base, f, guest.ID, company.ID, tc.arrival)
			group := findTestStayGroup(t, client, f.Prop.ID)
			client.AssertDatabaseHas("stay_groups", db.Values{"id": group.ID, "deposit_percent": tc.percent,
				"deposit_due_at": tc.deposit, "full_payment_due_at": tc.balance})
		})
	}
}

func TestAgentScheduleStagesOnGroupBooking(t *testing.T) {
	client, f, guest, base := groupBookingFixture(t)
	client.TravelTo(time.Date(2026, 10, 14, 12, 0, 0, 0, time.UTC))
	f.Plan.NightlyRate = numeric.MustParse("500.00")
	if err := model.Save(client.Context(), &f.Plan); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "update taxes set enabled = false where property_id = ?", f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	company := createAgentCompany(t, client, f, false)
	bookAgentGroup(client, base, f, guest.ID, company.ID, "2026-12-20")
	group := findTestStayGroup(t, client, f.Prop.ID)
	url := fmt.Sprintf("%s/%d", base, group.ID)
	client.Get(url).AssertInertia("Stays/Groups/Show").AssertProp("paymentSchedule.total", "1000.00").
		AssertProp("paymentSchedule.stages.0.label", "Deposit 50%").AssertProp("paymentSchedule.stages.0.amount", "500.00").
		AssertProp("paymentSchedule.stages.1.amount", "500.00")
	settings := "/p/" + f.Prop.Code + "/settings/agent-payments"
	client.PutJSON(settings, map[string]any{"percent": 30, "hours": 24, "days": 15}).AssertRedirect(settings)
	client.AssertDatabaseHas("stay_groups", db.Values{"id": group.ID, "deposit_percent": 50, "deposit_due_at": "2026-10-17 12:00:00+00"})
	seedAgentPaid(t, client, company, group, "300.00")
	client.Get(url).AssertInertia("Stays/Groups/Show").AssertProp("paymentSchedule.paid", "300.00").
		AssertProp("paymentSchedule.left_to_pay", "700.00")
	client.TravelTo(time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC))
	client.Get(url).AssertInertia("Stays/Groups/Show").AssertProp("paymentSchedule.stages.0.status", "overdue")
}

func TestDirectBillingCompanyHasNoPaymentSchedule(t *testing.T) {
	client, f, guest, base := groupBookingFixture(t)
	client.TravelTo(time.Date(2026, 10, 14, 12, 0, 0, 0, time.UTC))
	company := createAgentCompany(t, client, f, true)
	bookAgentGroup(client, base, f, guest.ID, company.ID, "2026-12-20")
	group := findTestStayGroup(t, client, f.Prop.ID)
	client.AssertDatabaseHas("stay_groups", db.Values{"id": group.ID, "company_id": company.ID, "deposit_due_at": nil})
}

func TestAgentScheduleSkipsImportedChannelBooking(t *testing.T) {
	client, f, _, _ := groupBookingFixture(t)
	ctx := client.Context()
	stay := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate.AddDays(5), f.Prop.BusinessDate.AddDays(7), client)
	channel, err := channels.GetOrCreateChannelProperty(ctx, &f.Prop)
	if err != nil {
		t.Fatal(err)
	}
	revision := models.ChannelBookingRevision{
		PropertyID: f.Prop.ID, ChannelPropertyID: channel.ID, StayID: &stay.ID,
		ExternalBookingID: "ota-booking", RevisionID: fmt.Sprintf("agent-schedule-%d", stay.ID),
		Kind: models.RevisionNew, Payload: "{}",
	}
	if err := model.Create(ctx, &revision); err != nil {
		t.Fatal(err)
	}
	company := createAgentCompany(t, client, f, false)
	url := fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, stay.ID)
	client.PutJSON(url+"/company", map[string]any{"company_id": company.ID}).AssertRedirect(url)
	group := findTestStayGroup(t, client, f.Prop.ID)
	client.AssertDatabaseHas("stay_groups", db.Values{"id": group.ID, "company_id": company.ID, "deposit_due_at": nil})
}

func createAgentCompany(t *testing.T, client *laraveltest.Client, f fixtures.StayFixture, direct bool) models.Company {
	t.Helper()
	base := "/p/" + f.Prop.Code + "/settings"
	client.PostJSON(base+"/companies", map[string]any{"name": "Travel Agent", "status": "active",
		"direct_bill_enabled": direct, "payment_schedule_enabled": true}).AssertRedirect(base + "/agent-payments")
	company, err := model.Query[models.Company]().WhereEq("property_id", f.Prop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return company
}

func bookAgentGroup(client *laraveltest.Client, base string, f fixtures.StayFixture, guestID, companyID int64, arrival string) {
	day, _ := time.Parse("2006-01-02", arrival)
	unit := groupTestUnit(f, f.UnitA.ID, 2)
	unit["arrival_date"], unit["departure_date"] = arrival, day.AddDate(0, 0, 2).Format("2006-01-02")
	client.PostJSON(base, map[string]any{"booker_id": guestID, "company_id": companyID, "billing_mode": "master_pays",
		"units": []any{unit}}).AssertRedirectContains(base + "/")
}

func seedAgentPaid(t *testing.T, client *laraveltest.Client, company models.Company, group models.StayGroup, amount string) {
	t.Helper()
	folioID, err := db.SelectOne[int64](client.Context(), `select id from folios where property_id = ? and master_stay_group_id = ? and payer_company_id = ?`,
		group.PropertyID, group.ID, company.ID)
	if err != nil {
		t.Fatal(err)
	}
	property, err := model.Query[models.Property]().WhereEq("id", group.PropertyID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	base := fmt.Sprintf("/p/%s/stay-groups/%d/folios", property.Code, group.ID)
	client.PostJSON(fmt.Sprintf("%s/%d/payments", base, folioID), map[string]any{
		"purpose": "advance", "amount": amount, "idempotency_key": fmt.Sprintf("agent-test:%d", folioID),
	}).AssertRedirect(base)
}
