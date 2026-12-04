package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func seedRoleByDefault(t *testing.T, client *laraveltest.Client, prop models.Property, def models.DefaultRole) models.Role {
	t.Helper()
	if err := actions.SeedDefaultRoles(client.Context(), &prop); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("property_id", prop.ID).WhereEq("default_role", def).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return role
}

func attachMembership(t *testing.T, client *laraveltest.Client, prop models.Property, user models.User, role models.Role) {
	t.Helper()
	m := models.PropertyMembership{PropertyID: prop.ID, UserID: user.ID, RoleID: role.ID}
	if err := model.Create(client.Context(), &m); err != nil {
		t.Fatal(err)
	}
}

func TestStaffInvitationLifecycleAndPermissions(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.User.State(factories.ForProperty(prop)))
	ownerRole := seedRoleByDefault(t, client, prop, models.RoleOwner)
	cleaningRole := seedRoleByDefault(t, client, prop, models.RoleCleaning)
	attachMembership(t, client, prop, owner, ownerRole)

	// Invite a cleaner via action so we receive the plain token.
	res, err := actions.InviteStaff(client.Context(), &prop, &owner, true, "cleaner@roommah.test", cleaningRole.ID)
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/invitations/"+res.PlainToken).AssertOK().AssertInertia("Auth/AcceptInvitation").AssertProp("valid", true)

	client.Post("/invitations/"+res.PlainToken, url.Values{
		"name":     {"Siti Aminah"},
		"password": {"securepass123"},
	}).AssertRedirect("/p/" + prop.Code + "/stays")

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
	owner := client.Create(factories.User.State(factories.ForProperty(prop)))
	managerRole := seedRoleByDefault(t, client, prop, models.RoleManager)

	res, err := actions.InviteStaff(client.Context(), &prop, &owner, true, "late@roommah.test", managerRole.ID)
	if err != nil {
		t.Fatal(err)
	}

	client.Travel(8 * 24 * time.Hour)
	client.Get("/invitations/"+res.PlainToken).AssertOK().AssertProp("valid", false)

	// Revoking an open invite frees the email.
	inv2, err := actions.InviteStaff(client.Context(), &prop, &owner, true, "revoked@roommah.test", managerRole.ID)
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
	ownerRole := seedRoleByDefault(t, client, prop, models.RoleOwner)
	managerRole := seedRoleByDefault(t, client, prop, models.RoleManager)
	attachMembership(t, client, prop, owner, ownerRole)
	attachMembership(t, client, prop, manager, managerRole)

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

	group, err := actions.CreatePropertyGroup(client.Context(), &admin, "Borneo Stays")
	if err != nil {
		t.Fatal(err)
	}
	_ = actions.AddPropertyToGroup(client.Context(), &admin, &propA, group.ID)
	_ = actions.AddPropertyToGroup(client.Context(), &admin, &propB, group.ID)

	ownerB := client.Create(factories.User.State(factories.ForProperty(propB)))
	ownerRoleB := seedRoleByDefault(t, client, propB, models.RoleOwner)
	cleaningRoleB := seedRoleByDefault(t, client, propB, models.RoleCleaning)
	attachMembership(t, client, propB, ownerB, ownerRoleB)

	staffA := client.Create(factories.User.State(factories.ForProperty(propA)))
	managerRoleA := seedRoleByDefault(t, client, propA, models.RoleManager)
	attachMembership(t, client, propA, staffA, managerRoleA)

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
