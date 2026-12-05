package onboarding_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/actions/core"
	"app/actions/ledger"
	"app/actions/onboarding"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestOnboardingRemindersFollowStallStagesAndDeduplicateByLocalDay(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 5, 20, 0, 0, 0, time.UTC))
	emails := mailtest.New(client)
	prop, owner := stalledProperty(t, client, models.PropertyOnboarding, 25*time.Hour)

	assertReminderCount(t, client, 1)
	assertReminderCount(t, client, 0)
	queued := emails.Sent[mails.OnboardingMail]()
	if len(queued) != 1 || !queued[0].HasTo(owner.Email) || !strings.HasSuffix(queued[0].Mailable.ActionURL, "/onboarding/basics") {
		t.Fatal("expected a single reminder that links to the first required step")
	}
	client.AssertDatabaseHas("onboarding_reminder_claims", db.Values{
		"property_id": prop.ID, "kind": models.OnboardingReminder24Hours, "local_day": "2026-12-06",
	})
	if _, err := db.Exec(client.Context(), "update properties set onboarding_reminder_stage = 0 where id = ?", prop.ID); err != nil {
		t.Fatal(err)
	}
	assertReminderCount(t, client, 0)

	client.Travel(48 * time.Hour)
	assertReminderCount(t, client, 1)
	assertReminderCount(t, client, 0)
	client.AssertDatabaseHas("onboarding_reminder_claims", db.Values{
		"property_id": prop.ID, "kind": models.OnboardingReminder72Hours, "local_day": "2026-12-08",
	})
	client.AssertDatabaseCount("staff_notifications", 2)
}

func TestOnboardingRemindersSkipIneligiblePropertiesAndRespectPreferences(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	for _, stage := range []models.PropertyStatus{models.PropertyLive, models.PropertySuspended, models.PropertyPendingApproval} {
		stalledProperty(t, client, stage, 80*time.Hour)
	}
	stalledProperty(t, client, models.PropertyOnboarding, 23*time.Hour)
	optedOut, owner := stalledProperty(t, client, models.PropertyOnboarding, 80*time.Hour)
	if err := core.SaveNotificationPreferences(client.Context(), &optedOut, &owner, []core.PreferenceInput{{
		Type: models.NotifOnboardingReminder, MailEnabled: false, InAppEnabled: false,
	}}); err != nil {
		t.Fatal(err)
	}
	sentBack, sentBackOwner := stalledProperty(t, client, models.PropertyRejected, 80*time.Hour)

	assertReminderCount(t, client, 1)
	sent := emails.Sent[mails.OnboardingMail]()
	if len(sent) != 1 || !sent[0].HasTo(sentBackOwner.Email) {
		t.Fatal("expected only the eligible owner to get a reminder")
	}
	client.AssertDatabaseHas("onboarding_reminder_claims", db.Values{"property_id": sentBack.ID, "kind": models.OnboardingReminder72Hours})
	client.AssertDatabaseCount("onboarding_reminder_claims", 1)
}

func stalledProperty(t *testing.T, client *laraveltest.Client, status models.PropertyStatus, forTime time.Duration) (models.Property, models.User) {
	t.Helper()
	prop := fixtures.SetupProperty(client, status)
	if _, err := db.Exec(client.Context(), "update properties set onboarding_started_at = ? where id = ?", date.Now(client.Context()).Add(-forTime), prop.ID); err != nil {
		t.Fatal(err)
	}
	if err := ledger.SeedPropertyDefaults(client.Context(), &prop); err != nil {
		t.Fatal(err)
	}
	return prop, client.Create(factories.OwnerOf(prop))
}

func assertReminderCount(t *testing.T, client *laraveltest.Client, want int) {
	t.Helper()
	count, err := onboarding.SendOnboardingReminders(client.Context())
	if err != nil || count != want {
		t.Fatalf("sent %d reminders, want %d, error %v", count, want, err)
	}
}
