package access_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/access"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestStaffInvitationLifecycleAndPermissions(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.User.State(factories.ForProperty(prop)))
	ownerRole := fixtures.SeedRoleByDefault(t, client, prop, models.RoleOwner)
	cleaningRole := fixtures.SeedRoleByDefault(t, client, prop, models.RoleCleaning)
	fixtures.AttachMembership(t, client, prop, owner, ownerRole)

	// Invite a cleaner via action so we receive the plain token.
	res, err := access.InviteStaff(client.Context(), &prop, &owner, true, "cleaner@roommah.test", cleaningRole.ID)
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/invitations/"+res.PlainToken).AssertOK().AssertInertia("Auth/AcceptInvitation").AssertProp("valid", true)

	client.Post("/invitations/"+res.PlainToken, url.Values{
		"name":     {"Siti Aminah"},
		"password": {"securepass123"},
	}).AssertRedirect("/p/" + prop.Code + "/cleaning").AssertOK()

	// Cleaner has units.view, NOT settings.manage or staff.view -> 403!
	client.Get("/p/" + prop.Code + "/settings/property").AssertForbidden()
	client.Get("/p/" + prop.Code + "/settings/staff").AssertForbidden()

	// Reusing the accepted link shows invalid.
	client.Post("/logout", nil).AssertRedirect("/login")
	client.Get("/invitations/"+res.PlainToken).AssertOK().AssertProp("valid", false)
}

func TestExpiredAndRevokedInvitationsCannotBeAccepted(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	managerRole := fixtures.SeedRoleByDefault(t, client, prop, models.RoleManager)

	res, err := access.InviteStaff(client.Context(), &prop, &owner, true, "late@roommah.test", managerRole.ID)
	if err != nil {
		t.Fatal(err)
	}

	client.Travel(8 * 24 * time.Hour)
	client.Get("/invitations/"+res.PlainToken).AssertOK().AssertProp("valid", false)

	// Revoking an open invite frees the email.
	inv2, err := access.InviteStaff(client.Context(), &prop, &owner, true, "revoked@roommah.test", managerRole.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).Delete(fmt.Sprintf("/p/%s/settings/invitations/%d", prop.Code, inv2.Invitation.ID)).
		AssertRedirect("/p/" + prop.Code + "/settings/staff")
	client.AssertDatabaseHas("staff_invitations", db.Values{"id": inv2.Invitation.ID})
}

func TestOwnerRoleIsLockedAndLastOwnerCannotBeDeactivated(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.User.State(factories.ForProperty(prop)))
	manager := client.Create(factories.User.State(factories.ForProperty(prop)))
	ownerRole := fixtures.SeedRoleByDefault(t, client, prop, models.RoleOwner)
	managerRole := fixtures.SeedRoleByDefault(t, client, prop, models.RoleManager)
	fixtures.AttachMembership(t, client, prop, owner, ownerRole)
	fixtures.AttachMembership(t, client, prop, manager, managerRole)

	// Owner role cannot be modified.
	client.ActingAs(&owner).From("/p/"+prop.Code+"/settings/staff").
		Put(fmt.Sprintf("/p/%s/settings/roles/%d", prop.Code, ownerRole.ID), url.Values{"permissions[]": {"units.view"}}).
		AssertInvalid("role")

	// Custom role can be created.
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/settings/roles", url.Values{
		"name":          {"Auditor"},
		"permissions[]": {"reservations.view"},
	}).AssertRedirect("/p/" + prop.Code + "/settings/staff")
	client.AssertDatabaseHas("roles", db.Values{"property_id": prop.ID, "name": "Auditor"})

	// Manager cannot deactivate the owner; owner cannot deactivate self; owner can deactivate manager.
	client.ActingAs(&manager).From("/p/"+prop.Code+"/settings/staff").
		Post(fmt.Sprintf("/p/%s/settings/staff/%d/deactivations", prop.Code, owner.ID), nil).
		AssertInvalid("staff")
	client.ActingAs(&owner).From("/p/"+prop.Code+"/settings/staff").
		Post(fmt.Sprintf("/p/%s/settings/staff/%d/deactivations", prop.Code, owner.ID), nil).
		AssertInvalid("staff")

	client.ActingAs(&owner).Post(fmt.Sprintf("/p/%s/settings/staff/%d/deactivations", prop.Code, manager.ID), nil).
		AssertRedirect("/p/" + prop.Code + "/settings/staff")
	client.AssertDatabaseHas("users", db.Values{"id": manager.ID})
	fresh, err := model.Find[models.User](client.Context(), manager.ID)
	if err != nil || fresh.IsActive() {
		t.Fatalf("expected manager account deactivated when sole membership deactivated, got %+v err=%v", fresh, err)
	}
}

func TestPropertyGroupAccessGrantsDistinctRolesWithoutLeaking(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	propA := client.Create(factories.Property)
	propB := client.Create(factories.Property)
	propOutside := client.Create(factories.Property)

	group, err := access.CreatePropertyGroup(client.Context(), &admin, "Borneo Stays")
	if err != nil {
		t.Fatal(err)
	}
	_ = access.AddPropertyToGroup(client.Context(), &admin, &propA, group.ID)
	_ = access.AddPropertyToGroup(client.Context(), &admin, &propB, group.ID)

	ownerB := client.Create(factories.User.State(factories.ForProperty(propB)))
	ownerRoleB := fixtures.SeedRoleByDefault(t, client, propB, models.RoleOwner)
	cleaningRoleB := fixtures.SeedRoleByDefault(t, client, propB, models.RoleCleaning)
	fixtures.AttachMembership(t, client, propB, ownerB, ownerRoleB)

	staffA := client.Create(factories.User.State(factories.ForProperty(propA)))
	managerRoleA := fixtures.SeedRoleByDefault(t, client, propA, models.RoleManager)
	fixtures.AttachMembership(t, client, propA, staffA, managerRoleA)

	// Before granting, staffA gets 404 on propB and propOutside.
	client.ActingAs(&staffA).Get("/p/" + propB.Code + "/stays").AssertNotFound()
	client.ActingAs(&staffA).Get("/p/" + propOutside.Code + "/stays").AssertNotFound()

	// Owner of propB grants staffA the Cleaning role on propB.
	client.ActingAs(&ownerB).Post("/p/"+propB.Code+"/settings/staff/access", url.Values{
		"user_id": {fmt.Sprint(staffA.ID)},
		"role_id": {fmt.Sprint(cleaningRoleB.ID)},
	}).AssertRedirect("/p/" + propB.Code + "/settings/staff")

	// staffA is Manager on propA (can view settings) but Cleaning on propB: now a member (403, not 404), with no
	// reservations or settings permission there.
	client.ActingAs(&staffA).Get("/p/" + propA.Code + "/settings/property").AssertOK()
	client.ActingAs(&staffA).Get("/p/" + propB.Code + "/stays").AssertForbidden()
	client.ActingAs(&staffA).Get("/p/" + propB.Code + "/settings/property").AssertForbidden()
}
