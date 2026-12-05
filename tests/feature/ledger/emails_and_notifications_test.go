package ledger_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/notificationtest"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/housekeeping"
	"app/actions/ledger"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/notifications"
	"app/tests"
	"app/tests/fixtures"
)

func TestGuestEmailsQueueWithoutGuestPIIInLogs(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ut := client.Create(factories.UnitType.For("property", prop))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))
	biz := prop.BusinessDate

	guestEmail := "nurul.huda@example.test"
	guestName := "Nurul Huda Private"

	// 1. Booking confirmation queued automatically on CreateStay.
	stay, err := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(unit.ID), RatePlanID: plan.ID,
		ArrivalDate: biz.AddDays(1), DepartureDate: biz.AddDays(3), Adults: 2,
		GuestName: guestName, GuestEmail: &guestEmail,
	})
	if err != nil {
		t.Fatal(err)
	}
	emails.AssertQueued(func(m mails.BookingConfirmation, email mail.QueuedEmail) bool {
		return m.Reference == stay.Reference && email.HasTo(guestEmail)
	})

	// 2. Scheduled pre-arrival reminder queues once and is idempotent.
	n1, err := ledger.QueuePreArrivalEmails(client.Context())
	if err != nil || n1 != 1 {
		t.Fatalf("expected 1 pre-arrival email, got %d (err=%v)", n1, err)
	}
	n2, err := ledger.QueuePreArrivalEmails(client.Context())
	if err != nil || n2 != 0 {
		t.Fatalf("expected 0 duplicate pre-arrival emails, got %d (err=%v)", n2, err)
	}
	emails.AssertQueued(func(m mails.PreArrival, email mail.QueuedEmail) bool {
		return m.Reference == stay.Reference && email.HasTo(guestEmail)
	})

	// 3. Check-in queues check-in details; payment & checkout queue receipt.
	_, _ = ledger.TransitionStayStatus(client.Context(), &prop, &owner, stay.ID, models.StayCheckedIn)
	emails.AssertQueued(func(m mails.CheckInDetails, email mail.QueuedEmail) bool {
		return m.Reference == stay.Reference && email.HasTo(guestEmail)
	})
	_, err = ledger.RecordPayment(client.Context(), &prop, &owner, stay.ID, ledger.RecordPaymentInput{
		Purpose: models.PurposeSettlement, Amount: numeric.MustParse("100.00"), IdempotencyKey: "pay-email-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	emails.AssertQueued(func(m mails.Receipt, email mail.QueuedEmail) bool {
		return m.Reference == stay.Reference && strings.Contains(m.Amount, "100.00") && email.HasTo(guestEmail)
	})

	// 4. Verify zero guest PII in activity_logs and mail_logs.
	client.AssertDatabaseHas("mail_logs", db.Values{"property_id": prop.ID, "stay_id": stay.ID, "email_type": "booking_confirmation"})
	actProps, _ := db.Select[string](client.Context(), "select coalesce(properties::text, '') from activity_logs where property_id = ?", prop.ID)
	for _, raw := range actProps {
		if strings.Contains(raw, guestEmail) || strings.Contains(raw, guestName) {
			t.Fatalf("guest PII leaked into activity_logs: %s", raw)
		}
	}
}

func TestGuestEmailTemplatesAndManualSend(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ut := client.Create(factories.UnitType.For("property", prop))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))

	// Reject unknown placeholder.
	client.ActingAs(&owner).From("/p/"+prop.Code+"/settings/emails").
		Put("/p/"+prop.Code+"/settings/emails/pre_arrival", url.Values{
			"subject": {"Welcome {guest_name}"},
			"body":    {"Hello {bad_placeholder}"},
		}).AssertInvalid("body")

	// Save custom template.
	client.ActingAs(&owner).Put("/p/"+prop.Code+"/settings/emails/pre_arrival", url.Values{
		"subject": {"Custom arrival for {reference}"},
		"body":    {"See you at {property_name}, {guest_name}!"},
	}).AssertRedirect("/p/" + prop.Code + "/settings/emails")

	guestEmail := "amir@example.test"
	stay, _ := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(unit.ID), RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate, DepartureDate: prop.BusinessDate.AddDays(2), Adults: 1,
		GuestName: "Amir", GuestEmail: &guestEmail,
	})

	client.ActingAs(&owner).Post(fmt.Sprintf("/p/%s/stays/%d/emails", prop.Code, stay.ID), url.Values{
		"kind": {string(models.EmailPreArrival)},
	}).AssertRedirect(fmt.Sprintf("/p/%s/stays/%d", prop.Code, stay.ID))

	emails.AssertQueued(func(m mails.PreArrival, email mail.QueuedEmail) bool {
		return email.Subject == "Custom arrival for "+stay.Reference && email.HasTo(guestEmail)
	})

	// Reset template and verify mail log page loads.
	client.ActingAs(&owner).Delete("/p/" + prop.Code + "/settings/emails/pre_arrival").
		AssertRedirect("/p/" + prop.Code + "/settings/emails")
	client.ActingAs(&owner).Get("/p/" + prop.Code + "/settings/mail-log").
		AssertOK().AssertInertia("Settings/MailLog")
}

func TestStaffNotificationsQueueRespectPreferencesAndInbox(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	ops := client.Create(factories.User.State(factories.ForProperty(prop)))
	fixtures.AttachMembership(t, client, prop, ops, fixtures.SeedRoleByDefault(t, client, prop, models.RoleOperations))
	cleaner := client.Create(factories.User.State(factories.ForProperty(prop)))
	fixtures.AttachMembership(t, client, prop, cleaner, fixtures.SeedRoleByDefault(t, client, prop, models.RoleCleaning))

	ut := client.Create(factories.UnitType.For("property", prop))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))

	// Booking created by owner notifies ops via queued notification + in-app inbox.
	stay, err := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: new(unit.ID), RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate, DepartureDate: prop.BusinessDate.AddDays(2), Adults: 1, GuestName: "Staff Notif Guest",
	})
	if err != nil {
		t.Fatal(err)
	}
	sent.AssertSentTo(&ops, func(n notificationtest.Sent[notifications.BookingCreated]) bool {
		return n.Queued && n.Notification.StayID == stay.ID
	})

	// Cleaner opts out of cleaning_assigned email via preferences; keeps in-app on.
	client.ActingAs(&cleaner).PutJSON("/p/"+prop.Code+"/settings/notifications", map[string]any{
		"preferences": []map[string]any{
			{"type": "cleaning_assigned", "mail_enabled": false, "in_app_enabled": true},
		},
	}).AssertRedirect("/p/" + prop.Code + "/settings/notifications")

	task, _ := housekeeping.CreateManualCleaningTask(client.Context(), &prop, &owner, housekeeping.ManualCleaningTaskInput{UnitID: unit.ID})
	_, _ = housekeeping.UpdateCleaningTaskAssignment(client.Context(), &prop, &owner, task.ID, new(cleaner.ID), false, false)

	sent.AssertNotSentTo[notifications.CleaningAssigned](&cleaner)
	client.ActingAs(&cleaner).Get("/p/"+prop.Code+"/notifications").
		AssertOK().AssertInertia("Notifications/Index").AssertProp("unreadCount", 1)

	// Mark all read clears unread count.
	client.ActingAs(&cleaner).Post("/p/"+prop.Code+"/notifications/read-all", nil).
		AssertRedirect("/p/" + prop.Code + "/notifications")
	client.ActingAs(&cleaner).Get("/p/"+prop.Code+"/notifications").
		AssertOK().AssertProp("unreadCount", 0)
}

func TestEmailAndNotificationRoutesEnforcePermissionsAndIsolation(t *testing.T) {
	client := tests.New(t)
	propA := client.Create(factories.Property)
	propB := client.Create(factories.Property)
	ownerA := client.Create(factories.OwnerOf(propA))
	ownerB := client.Create(factories.OwnerOf(propB))
	cleanerA := client.Create(factories.User.State(factories.ForProperty(propA)))
	fixtures.AttachMembership(t, client, propA, cleanerA, fixtures.SeedRoleByDefault(t, client, propA, models.RoleCleaning))

	// Custom role without notifications.view -> 403 on notifications routes.
	noNotifRole, err := access.CreateCustomRole(client.Context(), &propA, &ownerA, true, "No Notifications", []models.Permission{models.PermUnitsView})
	if err != nil {
		t.Fatal(err)
	}
	limited := client.Create(factories.User.State(factories.ForProperty(propA)))
	fixtures.AttachMembership(t, client, propA, limited, noNotifRole)

	utB := client.Create(factories.UnitType.For("property", propB))
	uB := client.Create(factories.Unit.For("property", propB).For("unit_type", utB))
	planB := client.Create(factories.RatePlan.For("property", propB).For("unit_type", utB))
	stayB, _ := ledger.CreateStay(client.Context(), &propB, &ownerB, ledger.CreateStayInput{
		UnitTypeID: utB.ID, UnitID: new(uB.ID), RatePlanID: planB.ID,
		ArrivalDate: propB.BusinessDate, DepartureDate: propB.BusinessDate.AddDays(2), Adults: 1, GuestName: "B",
	})

	// 403 checks.
	client.ActingAs(&cleanerA).Get("/p/" + propA.Code + "/settings/emails").AssertForbidden()
	client.ActingAs(&cleanerA).Get("/p/" + propA.Code + "/settings/mail-log").AssertForbidden()
	client.ActingAs(&cleanerA).Post(fmt.Sprintf("/p/%s/stays/%d/emails", propA.Code, stayB.ID), url.Values{"kind": {"receipt"}}).AssertForbidden()
	client.ActingAs(&limited).Get("/p/" + propA.Code + "/notifications").AssertForbidden()
	client.ActingAs(&limited).Get("/p/" + propA.Code + "/settings/notifications").AssertForbidden()

	// 404 cross-property checks.
	client.ActingAs(&ownerA).Get("/p/" + propB.Code + "/settings/emails").AssertNotFound()
	client.ActingAs(&ownerA).Get("/p/" + propB.Code + "/settings/mail-log").AssertNotFound()
	client.ActingAs(&ownerA).Get("/p/" + propB.Code + "/notifications").AssertNotFound()
	client.ActingAs(&ownerA).Post(fmt.Sprintf("/p/%s/stays/%d/emails", propA.Code, stayB.ID), url.Values{"kind": {"receipt"}}).AssertNotFound()
}
