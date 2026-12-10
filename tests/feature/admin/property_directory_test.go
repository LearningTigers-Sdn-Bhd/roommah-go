package admin_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestPropertyDirectorySortsByNameAndIgnoresUnknownSortColumns(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	for _, name := range []string{"bravo inn", "Alpha House", "Charlie Villa"} {
		client.Create(factories.Property, func(p *models.Property) { p.Name = name })
	}

	as := client.ActingAs(&admin)
	as.Get("/admin/properties?sort=name&dir=asc").AssertOK().
		AssertProp("properties.0.name", "Alpha House").
		AssertProp("properties.1.name", "bravo inn").
		AssertProp("properties.2.name", "Charlie Villa").
		AssertProp("filters.sort", "name").AssertProp("filters.dir", "asc")
	as.Get("/admin/properties?sort=name&dir=desc").AssertProp("properties.0.name", "Charlie Villa")
	as.Get("/admin/properties?sort=id;drop&dir=sideways").AssertOK().
		AssertProp("filters.sort", "created").AssertProp("filters.dir", "desc")
}

func TestPropertyDirectoryPagesTwentyFiveRowsAndReportsTheTotal(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	for range 27 {
		client.Create(factories.Property)
	}

	as := client.ActingAs(&admin)
	as.Get("/admin/properties").AssertOK().
		AssertProp("total", 27).AssertProp("pageSize", 25).AssertPropMissing("properties.25")
	as.Get("/admin/properties?page=2").AssertOK().
		AssertProp("filters.page", 2).AssertPropMissing("properties.2")
}

func TestAdminAddsAPropertyInAnotherSoutheastAsianCountryAndLandsOnItsPage(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).Post("/admin/properties", url.Values{
		"name": {"Orchard Loft"}, "country_code": {"SG"}, "currency": {"SGD"},
	}).AssertRedirect("/admin/properties/RM1101")

	prop, err := model.Query[models.Property]().WhereEq("name", "Orchard Loft").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if prop.CountryCode != "SG" || prop.Currency != "SGD" {
		t.Fatalf("got country=%s currency=%s, want SG SGD", prop.CountryCode, prop.Currency)
	}
}

func TestAdminAddsAPropertyWithTypeAndInvitesTheOwnerInOneStep(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.Admin))
	taken := client.Create(factories.User)
	as := client.ActingAs(&admin)

	as.From("/admin/properties").Post("/admin/properties", url.Values{"name": {"Bay Suites"}, "property_type": {"castle"}}).
		AssertInvalid("property_type")
	as.From("/admin/properties").Post("/admin/properties", url.Values{"name": {"Bay Suites"}, "owner_email": {"someone@example.test"}}).
		AssertInvalid("owner_name")
	as.From("/admin/properties").Post("/admin/properties", url.Values{"name": {"Bay Suites"}, "owner_name": {"Linda"}, "owner_email": {taken.Email}}).
		AssertInvalid("owner_email")
	client.AssertDatabaseCount("properties", 0)

	as.Post("/admin/properties", url.Values{
		"name": {"Bay Suites"}, "property_type": {"homestay"}, "owner_name": {"Linda Chin"}, "owner_email": {"New.Owner@Example.test"},
	}).AssertRedirect("/admin/properties/RM1101")

	prop, err := model.Query[models.Property]().WhereEq("name", "Bay Suites").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if prop.PropertyType == nil || *prop.PropertyType != models.PropertyHomestay {
		t.Fatalf("got type %v, want homestay", prop.PropertyType)
	}
	invites := emails.Queued[mails.FirstOwnerInvitation]()
	if len(invites) != 1 || !invites[0].HasTo("new.owner@example.test") {
		t.Fatalf("expected one invitation to new.owner@example.test, got %d", len(invites))
	}
	if invites[0].Mailable.OwnerName != "Linda Chin" {
		t.Fatalf("invitation should greet the owner by name, got %q", invites[0].Mailable.OwnerName)
	}
	acceptURL, err := url.Parse(invites[0].Mailable.AcceptURL)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(acceptURL.Path).AssertInertia("Auth/AcceptInvitation").AssertProp("name", "Linda Chin")
}

func TestAdminAddsAPropertyWithAnOwnerAccountAndInitialPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.Admin))
	as := client.ActingAs(&admin)
	form := func(extra url.Values) url.Values {
		values := url.Values{"name": {"Hill Villa"}, "owner_name": {"Linda Chin"}, "owner_email": {"linda@example.test"}, "setup": {"password"}}
		for key, value := range extra {
			values[key] = value
		}
		return values
	}

	as.From("/admin/properties").Post("/admin/properties", form(url.Values{"initial_password": {"short"}})).AssertInvalid("initial_password")
	client.AssertDatabaseCount("properties", 0)

	as.Post("/admin/properties", form(url.Values{"initial_password": {"a-good-password-1"}, "email_verified": {"true"}})).
		AssertRedirect("/admin/properties/RM1101")
	owner, err := model.Query[models.User]().WhereEq("email", "linda@example.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if owner.Name != "Linda Chin" || owner.EmailVerifiedAt == nil || !owner.MustChangePassword || owner.TemporaryPasswordExpiresAt == nil {
		t.Fatalf("owner should be verified and forced to change the password: %+v", owner)
	}
	prop, err := model.Query[models.Property]().WhereEq("name", "Hill Villa").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("property_id", prop.ID).WhereEq("default_role", models.RoleOwner).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("property_memberships", db.Values{"property_id": prop.ID, "user_id": owner.ID, "role_id": role.ID})
	client.AssertDatabaseHas("activity_logs", db.Values{"property_id": prop.ID, "event": "owner.created-with-password"})
	if n := len(emails.Queued[mails.FirstOwnerInvitation]()); n != 0 {
		t.Fatalf("no setup link should be emailed with an initial password, got %d", n)
	}
}
