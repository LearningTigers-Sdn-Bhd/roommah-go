package onboarding_test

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

func TestAdminInvitesFirstOwnerThroughStaffInvitation(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.Admin))
	client.ActingAs(&admin).Post("/admin/properties", url.Values{"name": {"Bay Suites"}}).AssertRedirect("/admin/properties/RM1101")
	prop, err := model.Query[models.Property]().WhereEq("name", "Bay Suites").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := "/admin/properties/" + prop.Code + "/owner-invitations"
	other := client.Create(factories.Property)
	outsider := client.Create(factories.OwnerOf(other))
	client.ActingAs(&outsider).Get(path).AssertForbidden()
	client.ActingAs(&outsider).Post(path, nil).AssertForbidden()
	client.ActingAs(&admin).Get("/admin/properties/RM0000/owner-invitations").AssertNotFound()
	client.ActingAs(&admin).Post("/admin/properties/RM0000/owner-invitations", url.Values{"email": {"owner@example.test"}}).AssertNotFound()

	client.ActingAs(&admin).Get(path).AssertOK().AssertInertia("Admin/InviteOwner")
	client.ActingAs(&admin).Post(path, url.Values{"email": {"owner@example.test"}}).AssertRedirect("/admin/properties")
	client.ActingAs(&admin).From(path).Post(path, url.Values{"email": {"other@example.test"}}).AssertInvalid("email")
	invites := emails.Queued[mails.FirstOwnerInvitation]()
	if len(invites) != 1 || !invites[0].HasTo("owner@example.test") {
		t.Fatalf("expected one email to the invited owner, got %v", len(invites))
	}

	acceptURL, err := url.Parse(invites[0].Mailable.AcceptURL)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(acceptURL.Path).AssertInertia("Auth/AcceptInvitation").AssertProp("valid", true)
	client.Post(acceptURL.Path, url.Values{"name": {"Bay Owner"}, "password": {"my-password"}}).AssertRedirect("/p/" + prop.Code + "/onboarding")
	owner, err := model.Query[models.User]().WhereEq("email", "owner@example.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("property_id", prop.ID).WhereEq("default_role", models.RoleOwner).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("property_memberships", db.Values{"property_id": prop.ID, "user_id": owner.ID, "role_id": role.ID})
	client.ActingAs(&admin).From(path).Post(path, url.Values{"email": {"other@example.test"}}).AssertInvalid("email")
}
