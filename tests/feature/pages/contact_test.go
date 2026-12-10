package pages_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestPublicContactAndAdminInbox(t *testing.T) {
	client := tests.New(t)
	mailbox := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.Admin))
	staff := client.Create(factories.User)
	client.Get("/").AssertOK().AssertInertia("Welcome")
	form := url.Values{
		"property_name": {"Garden Suites"}, "location": {"Kuching"}, "name": {"Lina"},
		"email": {"Lina@example.test"}, "phone": {"+60 12 345 6789"}, "unit_count": {"7"}, "message": {"Can you help with our turnovers?"},
	}
	form.Set("website", "spam")
	client.From("/").Post("/contact", form).AssertInvalid("website")
	client.AssertDatabaseEmpty("contact_enquiries")
	form.Del("website")
	client.From("/").Post("/contact", form).AssertRedirect("/#contact").
		AssertOK().AssertInertia("Welcome").AssertFlash("contactSent", true)
	client.AssertDatabaseHas("contact_enquiries", db.Values{"property_name": "Garden Suites", "email": "lina@example.test", "status": "new"})
	emails := mailbox.QueuedEmails()
	if len(emails) != 1 || !emails[0].HasTo(admin.Email) {
		t.Fatal("expected one notice to the platform admin")
	}
	client.ActingAs(&staff).Get("/admin/enquiries").AssertNotFound()
	client.ActingAs(&admin).Get("/admin/enquiries?status=new").AssertOK().AssertInertia("Admin/Enquiries").
		AssertProp("enquiries.0.property_name", "Garden Suites")
}

func TestContactThrottlesByIP(t *testing.T) {
	client := tests.New(t)
	for range 5 {
		client.From("/").Post("/contact", nil).AssertInvalid("property_name")
	}
	client.Post("/contact", nil).AssertStatus(429)
	client.AssertDatabaseEmpty("contact_enquiries")
}
