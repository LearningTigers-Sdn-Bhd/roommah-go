package ledger_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/jobs"
	"app/mails"
	"app/models"
)

const agentEmail = "agent@example.test"

func TestSendAgentPaymentRemindersLifecycle(t *testing.T) {
	client, group, _ := setupAgentReminder(t, new(agentEmail))
	emails := mailtest.New(client)
	for _, tc := range []struct {
		now  string
		sent int
	}{
		{"2026-10-14 12:15", 1},
		{"2026-10-15 12:15", 0},
		{"2026-10-16 13:00", 1},
		{"2026-10-17 13:00", 1},
		{"2026-10-18 13:00", 0},
	} {
		travelAgentTime(t, client, tc.now)
		reconcileAgentReminders(t, client, tc.sent)
	}
	client.Attempt(jobs.SendAgentPaymentReminders{}).AssertSucceeded()
	emails.AssertSentTimes[mails.AgentPaymentReminder](3)
	emails.AssertSent(func(m mails.AgentPaymentReminder, email *mail.Email) bool {
		return m.Kind == models.AgentReminderSchedule && email.HasTo(agentEmail) && len(m.Stages) == 2 &&
			m.Stages[0].Amount == "500.00" && m.Stages[0].Due == "17 Oct 2026, 20:00" &&
			m.Stages[1].Due == "20 Nov 2026, 23:59" && strings.Contains(email.Text, "Guest pays at the property") &&
			strings.Contains(email.Text, "/portal/") &&
			strings.Contains(email.Text, fmt.Sprintf("/bookings/%d/payments", group.ID))
	})
	emails.AssertSent(func(m mails.AgentPaymentReminder, _ *mail.Email) bool {
		return m.Kind == models.AgentReminderOverdue && m.AmountDue == "500.00" && m.StageLabel == "Deposit 50%"
	})
	for _, claim := range []struct {
		stage models.AgentReminderStage
		kind  models.AgentReminderKind
	}{
		{models.AgentReminderAll, models.AgentReminderSchedule},
		{models.AgentReminderDeposit, models.AgentReminderUpcoming},
		{models.AgentReminderDeposit, models.AgentReminderOverdue},
	} {
		client.AssertDatabaseHas("agent_payment_reminders", db.Values{
			"property_id": group.PropertyID, "stay_group_id": group.ID, "stage": claim.stage, "kind": claim.kind,
		})
	}
	client.AssertDatabaseCount("agent_payment_reminders", 3)
}

func TestAgentRemindersRecipientsAndGuards(t *testing.T) {
	client, group, company := setupAgentReminder(t, nil)
	ctx := client.Context()
	emails := mailtest.New(client)
	travelAgentTime(t, client, "2026-10-18 12:15")
	reconcileAgentReminders(t, client, 0)
	client.AssertDatabaseCount("agent_payment_reminders", 0)
	company.ContactEmail, company.DirectBillEnabled = new(agentEmail), true
	if err := model.Save(ctx, &company); err != nil {
		t.Fatal(err)
	}
	reconcileAgentReminders(t, client, 0)
	company.DirectBillEnabled, company.PaymentScheduleEnabled = false, false
	if err := model.Save(ctx, &company); err != nil {
		t.Fatal(err)
	}
	reconcileAgentReminders(t, client, 0)
	company.PaymentScheduleEnabled = true
	if err := model.Save(ctx, &company); err != nil {
		t.Fatal(err)
	}
	for _, status := range []models.StayStatus{models.StayCancelled, models.StayCheckedOut} {
		if _, err := db.Exec(ctx, "update stays set status = ? where property_id = ? and stay_group_id = ?", status, group.PropertyID, group.ID); err != nil {
			t.Fatal(err)
		}
		if status == models.StayCancelled {
			reconcileAgentReminders(t, client, 0)
		}
	}
	seedCompletedAgentCharges(t, client, group)
	if _, err := db.Exec(ctx, "update folios set status = 'closed', closed_at = now() where property_id = ? and master_stay_group_id = ?", group.PropertyID, group.ID); err != nil {
		t.Fatal(err)
	}
	reconcileAgentReminders(t, client, 0)
	emails.AssertNothingSent()
	if _, err := db.Exec(ctx, "update folios set status = 'open', closed_at = null where property_id = ? and master_stay_group_id = ?", group.PropertyID, group.ID); err != nil {
		t.Fatal(err)
	}
	reconcileAgentReminders(t, client, 2)
	emails.AssertSentTimes[mails.AgentPaymentReminder](2)
}

func TestAgentReminderAdvancesToBalanceAfterDeposit(t *testing.T) {
	client, group, company := setupAgentReminder(t, new(agentEmail))
	seedAgentPaid(t, client, company, group, "500.00")
	emails := mailtest.New(client)
	travelAgentTime(t, client, "2026-11-25 12:00")
	reconcileAgentReminders(t, client, 2)
	emails.AssertSent(func(m mails.AgentPaymentReminder, _ *mail.Email) bool {
		return m.Kind == models.AgentReminderOverdue && m.StageLabel == "Balance" && m.AmountDue == "500.00"
	})
	client.AssertDatabaseHas("agent_payment_reminders", db.Values{
		"stay_group_id": group.ID, "stage": models.AgentReminderBalance, "kind": models.AgentReminderOverdue,
	})
}

func setupAgentReminder(t *testing.T, email *string) (*laraveltest.Client, models.StayGroup, models.Company) {
	t.Helper()
	client, f, guest, base := groupBookingFixture(t)
	travelAgentTime(t, client, "2026-10-14 12:00")
	f.Plan.NightlyRate = numeric.MustParse("500.00")
	if err := model.Save(client.Context(), &f.Plan); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "update taxes set enabled = false where property_id = ?", f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	company := createAgentCompany(t, client, f, false)
	company.ContactEmail = email
	if err := model.Save(client.Context(), &company); err != nil {
		t.Fatal(err)
	}
	bookAgentGroup(client, base, f, guest.ID, company.ID, "2026-12-20")
	return client, findTestStayGroup(t, client, f.Prop.ID), company
}

func seedCompletedAgentCharges(t *testing.T, client *laraveltest.Client, group models.StayGroup) {
	t.Helper()
	if _, err := db.Exec(client.Context(), `
		insert into folio_lines(folio_id, kind, description, quantity, unit_amount, amount, service_date, posting_date, idempotency_key)
		select f.id, 'charge', 'Unit nights', 2, 500.00, 1000.00, p.business_date, p.business_date, 'completed-agent:' || f.id
		from folios f join properties p on p.id = f.property_id where f.property_id = ? and f.master_stay_group_id = ?
	`, group.PropertyID, group.ID); err != nil {
		t.Fatal(err)
	}
}

func travelAgentTime(t *testing.T, client *laraveltest.Client, now string) {
	t.Helper()
	when, err := time.Parse("2006-01-02 15:04", now)
	if err != nil {
		t.Fatal(err)
	}
	client.TravelTo(when)
}

func reconcileAgentReminders(t *testing.T, client *laraveltest.Client, want int) {
	t.Helper()
	got, err := ledger.SendAgentPaymentReminders(client.Context())
	if err != nil || got != want {
		t.Fatalf("agent reminders = %d, %v, want %d", got, err, want)
	}
}
