package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOperationsRoutesRequireMatchingPermission(t *testing.T) {
	client := tests.New(t)
	fx := createSpikeFixture(client)
	stay := createBookedStay(t, fx, date.Date{Year: 2026, Month: 10, Day: 12}, date.Date{Year: 2026, Month: 10, Day: 13}, client)
	base := "/p/" + fx.prop.Code
	stayURL := fmt.Sprintf("%s/stays/%d", base, stay.ID)

	cleaner := client.Create(factories.User)
	attachMembership(t, client, fx.prop, cleaner, seedRoleByDefault(t, client, fx.prop, models.RoleCleaning))

	// Cleaning only has units.view: every reservation and ledger route is refused.
	as := client.ActingAs(&cleaner)
	as.Get(base + "/stays").AssertForbidden()
	as.Get(base + "/stays/create").AssertForbidden()
	as.Post(base+"/stays", nil).AssertForbidden()
	as.Get(stayURL + "/folio").AssertForbidden()
	as.Post(stayURL+"/night-charges", nil).AssertForbidden()
	as.Post(stayURL+"/payments", nil).AssertForbidden()
	as.Post(stayURL+"/folio-lines/1/reversals", nil).AssertForbidden()
	as.Post(stayURL+"/folio-closures", nil).AssertForbidden()
	as.Delete(stayURL + "/folio-closures").AssertForbidden()
	as.Post(base+"/business-date", nil).AssertForbidden()

	ops := client.Create(factories.User)
	attachMembership(t, client, fx.prop, ops, seedRoleByDefault(t, client, fx.prop, models.RoleOperations))

	// Operations runs the night audit and views stays, but cannot reverse lines or reopen folios.
	client.ActingAs(&ops).Get(base + "/stays").AssertOK()
	client.ActingAs(&ops).From(base+"/stays").Post(base+"/business-date", nil).AssertRedirect(base + "/stays")
	client.ActingAs(&ops).Post(stayURL+"/folio-lines/1/reversals", nil).AssertForbidden()
	client.ActingAs(&ops).Delete(stayURL + "/folio-closures").AssertForbidden()
}

func TestSuspendedPropertyRefusesStaff(t *testing.T) {
	client := tests.New(t)
	fx := createSpikeFixture(client)

	client.ActingAs(&fx.user).Get("/p/" + fx.prop.Code + "/stays").AssertOK()

	if _, err := db.Exec(client.Context(), "update properties set status = ? where id = ?", models.PropertySuspended, fx.prop.ID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&fx.user).Get("/p/" + fx.prop.Code + "/stays").AssertForbidden()
	client.ActingAs(&fx.user).Post("/p/"+fx.prop.Code+"/business-date", nil).AssertForbidden()
}

func TestNonOwnerCannotGrantPermissionsTheyLack(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	manager := client.Create(factories.User)
	attachMembership(t, client, prop, manager, seedRoleByDefault(t, client, prop, models.RoleManager))

	// A custom role holding roles.manage, which the manager does not have.
	powerful, err := actions.CreateCustomRole(client.Context(), &prop, &owner, true, "Admin helper", []models.Permission{models.PermRolesManage})
	if err != nil {
		t.Fatal(err)
	}
	staffURL := "/p/" + prop.Code + "/settings/staff"

	client.ActingAs(&manager).From(staffURL).Post("/p/"+prop.Code+"/settings/invitations", url.Values{
		"email":   {"helper@roommah.test"},
		"role_id": {fmt.Sprint(powerful.ID)},
	}).AssertInvalid("role_id")
	client.AssertDatabaseMissing("staff_invitations", db.Values{"email": "helper@roommah.test"})

	// The owner may.
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/settings/invitations", url.Values{
		"email":   {"helper@roommah.test"},
		"role_id": {fmt.Sprint(powerful.ID)},
	}).AssertRedirect(staffURL)
}
