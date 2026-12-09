package ledger_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/notificationtest"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/notifications"
	"app/tests"
	"app/tests/fixtures"
)

func TestAllNotificationTypesPersistAndEnforceChannelAndMandatoryRules(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ctx := client.Context()

	inputs := make([]core.PreferenceInput, 0, len(models.AllNotificationTypes()))
	for _, nt := range models.AllNotificationTypes() {
		inputs = append(inputs, core.PreferenceInput{
			Type:         nt,
			MailEnabled:  !nt.SupportsMail(),
			InAppEnabled: false,
		})
	}
	if err := core.SaveNotificationPreferences(ctx, &prop, &owner, inputs); err != nil {
		t.Fatalf("save all notification preferences: %v", err)
	}

	rows, err := core.ListNotificationPreferences(ctx, &prop, &owner)
	if err != nil {
		t.Fatalf("list preferences: %v", err)
	}
	if len(rows) != len(models.AllNotificationTypes()) {
		t.Fatalf("expected %d rows, got %d", len(models.AllNotificationTypes()), len(rows))
	}

	for _, r := range rows {
		meta := r.Type.Meta()
		if !meta.SupportsMail && r.MailEnabled {
			t.Errorf("%s is in-app-only but MailEnabled=true", r.Type)
		}
		if meta.SupportsMail && !meta.CanOptOutMail && !r.MailEnabled {
			t.Errorf("%s has mandatory mail but MailEnabled=false", r.Type)
		}
		if !meta.CanOptOutInApp && !r.InAppEnabled {
			t.Errorf("%s has mandatory in-app but InAppEnabled=false", r.Type)
		}
		if meta.SupportsInApp && meta.CanOptOutInApp && r.InAppEnabled {
			t.Errorf("%s allows in-app opt-out but stayed enabled", r.Type)
		}
	}
}

func TestPortedNotificationTypesDispatchExpectedChannels(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	f := fixtures.CreateStayFixture(client)
	ctx := client.Context()

	stay, err := ledger.CreateStay(ctx, &f.Prop, &f.User, ledger.CreateStayInput{
		UnitTypeID: f.UnitType.ID, UnitID: new(f.UnitA.ID), RatePlanID: f.Plan.ID,
		ArrivalDate: f.Prop.BusinessDate, DepartureDate: f.Prop.BusinessDate.AddDays(2),
		Adults: 1, GuestName: "Azlan",
	})
	if err != nil {
		t.Fatal(err)
	}

	_ = core.SaveNotificationPreferences(ctx, &f.Prop, &f.User, []core.PreferenceInput{
		{Type: models.NotifNightAuditExceptions, MailEnabled: false, InAppEnabled: false},
		{Type: models.NotifNightAuditFailed, MailEnabled: false, InAppEnabled: false},
	})
	audit := models.NightAudit{ID: 77, PropertyID: f.Prop.ID}
	if err := core.NotifyNightAuditExceptions(ctx, &f.Prop, nil, audit, f.Prop.BusinessDate, 3, 2); err != nil {
		t.Fatal(err)
	}
	if err := core.NotifyNightAuditFailed(ctx, &f.Prop, nil, audit.ID, f.Prop.BusinessDate); err != nil {
		t.Fatal(err)
	}
	sent.AssertSentTo(&f.User, func(n notificationtest.Sent[notifications.NightAuditExceptions]) bool {
		return n.Notification.AuditID == 77
	})
	sent.AssertSentTo(&f.User, func(n notificationtest.Sent[notifications.NightAuditFailed]) bool {
		return n.Notification.AuditID == 77
	})
	client.AssertDatabaseHas("staff_notifications", db.Values{"user_id": f.User.ID, "notification_type": models.NotifNightAuditExceptions})
	client.AssertDatabaseHas("staff_notifications", db.Values{"user_id": f.User.ID, "notification_type": models.NotifNightAuditFailed})

	if err := core.NotifyOnlineBookingReceived(ctx, &f.Prop, stay); err != nil {
		t.Fatal(err)
	}
	if err := core.NotifyOnlineBookingCancelled(ctx, &f.Prop, stay, numeric.MustParse("120.00")); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("staff_notifications", db.Values{"user_id": f.User.ID, "notification_type": models.NotifOnlineBookingReceived})
	client.AssertDatabaseHas("staff_notifications", db.Values{"user_id": f.User.ID, "notification_type": models.NotifOnlineBookingCancelled})

	if err := core.NotifySelfCheckedIn(ctx, &f.Prop, stay, "Lobby 1", f.UnitA.Name); err != nil {
		t.Fatal(err)
	}
	if err := core.NotifyWalkInBooked(ctx, &f.Prop, stay, "Lobby 1"); err != nil {
		t.Fatal(err)
	}
	sub := models.EInvoiceSubmission{ID: 9, PropertyID: f.Prop.ID, Number: "INV-2026-0009"}
	if err := core.NotifyEInvoiceRejected(ctx, &f.Prop, sub, "Invalid buyer TIN."); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("staff_notifications", db.Values{"user_id": f.User.ID, "notification_type": models.NotifSelfCheckedIn})
	client.AssertDatabaseHas("staff_notifications", db.Values{"user_id": f.User.ID, "notification_type": models.NotifWalkInBooked})
	client.AssertDatabaseHas("staff_notifications", db.Values{"user_id": f.User.ID, "notification_type": models.NotifEInvoiceRejected})
}
