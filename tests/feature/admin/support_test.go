package admin_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestSupportAccessScopesStaffAndImmediatelyNotifiesOwnerForRefund(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	fx := fixtures.CreateStayFixture(client)
	prop, owner := fx.Prop, fx.User
	stay := fixtures.CreateBookedStay(t, fx, prop.BusinessDate, prop.BusinessDate.AddDays(2), client)
	paid, err := ledger.RecordCashPayment(client.Context(), &prop, &owner, stay.ID, ledger.RecordPaymentInput{
		Purpose: models.PurposeAdvance, Amount: numeric.MustParse("80.00"), IdempotencyKey: "support-test-payment",
	})
	if err != nil {
		t.Fatal(err)
	}
	admin := client.Create(factories.User.State(factories.Admin))
	path := "/admin/properties/" + prop.Code + "/support-access"
	client.ActingAs(&owner).Get("/admin/properties/" + prop.Code).AssertNotFound()
	client.Post("/login", url.Values{"email": {admin.Email}, "password": {"password"}}).AssertRedirect("/admin")
	client.Get("/admin/properties/"+prop.Code).AssertOK().AssertProp("shell.support_staff.0.email", owner.Email)
	client.From(path).Post(path, url.Values{"staff_id": {fixtures.Itoa(owner.ID)}}).AssertInvalid("reason")
	client.Post(path, url.Values{"staff_id": {fixtures.Itoa(admin.ID)}, "reason": {"Fix a duplicated deposit"}}).AssertNotFound()
	client.Post(path, url.Values{"staff_id": {fixtures.Itoa(owner.ID)}, "reason": {"Fix a duplicated deposit"}}).
		AssertRedirect("/p/" + prop.Code + "/stays")
	client.Get("/p/"+prop.Code+"/stays").AssertOK().AssertInertia("Stays/Index").
		AssertProp("supportSession.staff", owner.Name)
	client.Put("/account/password", nil).AssertForbidden()
	client.Put("/p/"+prop.Code+"/settings/support", url.Values{"allowed": {"false"}}).AssertForbidden()
	client.Post(path, nil).AssertForbidden()

	refundPath := "/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID) + "/payments/" + fixtures.Itoa(paid.Payment.ID) + "/refunds"
	client.Post(refundPath, url.Values{"amount": {"40.00"}, "idempotency_key": {"support-test-refund"}}).
		AssertRedirect("/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID) + "/folio")
	client.AssertDatabaseHas("activity_logs", db.Values{"event": "payment.refunded", "causer_id": admin.ID, "property_id": prop.ID})
	notice, err := model.Query[models.StaffNotification]().WhereEq("user_id", owner.ID).WhereEq("notification_type", models.NotifSupportCorrection).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, detail := range []string{"40.00", paid.Folio.Number, "Fix a duplicated deposit"} {
		if !strings.Contains(notice.Body, detail) {
			t.Errorf("support notification lacks %q", detail)
		}
	}
	emails.AssertNothingSent()
	client.Delete("/support/session").AssertRedirect("/admin")
	client.AssertDatabaseHas("activity_logs", db.Values{"event": "support.ended", "causer_id": admin.ID, "property_id": prop.ID})
	queued := emails.QueuedEmails()
	if len(queued) != 1 || !queued[0].HasTo(owner.Email) || !strings.Contains(queued[0].Text, paid.Folio.Number) {
		t.Fatal("expected one session summary naming the corrected folio")
	}
}

func TestSupportAccessExpiresAndRestoresAdmin(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	admin := client.Create(factories.User.State(factories.Admin))
	client.Post("/login", url.Values{"email": {admin.Email}, "password": {"password"}}).AssertRedirect("/admin")
	client.Post("/admin/properties/"+prop.Code+"/support-access", url.Values{"staff_id": {fixtures.Itoa(owner.ID)}, "reason": {"Check owner setup"}}).
		AssertRedirect("/p/" + prop.Code + "/stays")
	client.Travel(31 * time.Minute)
	client.Get("/p/" + prop.Code + "/stays").AssertRedirect("/admin")
	client.Get("/admin").AssertOK().AssertInertia("Admin/Dashboard").AssertPropMissing("supportSession")
	client.AssertDatabaseHas("activity_logs", db.Values{"event": "support.ended", "causer_id": admin.ID, "property_id": prop.ID})
}
