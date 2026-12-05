package access_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestCleanerLandsOnCleaningPageAfterLoginAndNeverGetsForbidden(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	cleaningRole := fixtures.SeedRoleByDefault(t, client, prop, models.RoleCleaning)
	cleaner := client.Create(factories.User.State(factories.ForProperty(prop)))
	fixtures.AttachMembership(t, client, prop, cleaner, cleaningRole)
	tests.TrustBrowser(t, client, cleaner)

	client.Post("/login", url.Values{
		"email":    {cleaner.Email},
		"password": {"password"},
	}).AssertRedirect("/p/" + prop.Code + "/cleaning").AssertOK().AssertInertia("Cleaning/Index")

	client.Get("/p/" + prop.Code).AssertRedirect("/p/" + prop.Code + "/cleaning").AssertOK()
	client.Get("/p/" + prop.Code + "/stays").AssertStatus(403)
}

func TestNonOwnerCannotGrantFrontOfficePermissionsTheyDoNotHold(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	ownerRole := fixtures.SeedRoleByDefault(t, client, prop, models.RoleOwner)
	managerRole := fixtures.SeedRoleByDefault(t, client, prop, models.RoleManager)
	manager := client.Create(factories.User.State(factories.ForProperty(prop)))
	fixtures.AttachMembership(t, client, prop, manager, managerRole)

	// Manager lacks guests.anonymize (Owner-only), so inviting someone with the Owner role is refused.
	client.ActingAs(&manager).From("/p/"+prop.Code+"/settings/staff").
		Post("/p/"+prop.Code+"/settings/invitations", url.Values{
			"email":   {"escalate@roommah.test"},
			"role_id": {fixtures.Itoa(ownerRole.ID)},
		}).AssertInvalid("role_id")
}
