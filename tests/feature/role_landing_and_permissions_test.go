package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCleanerLandsOnCleaningPageAfterLoginAndNeverGetsForbidden(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	cleaningRole := seedRoleByDefault(t, client, prop, models.RoleCleaning)
	cleaner := client.Create(factories.User.State(factories.ForProperty(prop)))
	attachMembership(t, client, prop, cleaner, cleaningRole)
	tests.TrustBrowser(t, client, cleaner)

	client.Post("/login", url.Values{
		"email":    {cleaner.Email},
		"password": {"password"},
	}).AssertRedirect("/p/" + prop.Code + "/cleaning").AssertOK().AssertInertia("Cleaning/Index")

	client.Get("/p/" + prop.Code).AssertRedirect("/p/" + prop.Code + "/cleaning").AssertOK()
	client.Get("/p/" + prop.Code + "/stays").AssertStatus(403)
}

func TestNonOwnerCannotGrantPhase2PermissionsTheyDoNotHold(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	ownerRole := seedRoleByDefault(t, client, prop, models.RoleOwner)
	managerRole := seedRoleByDefault(t, client, prop, models.RoleManager)
	manager := client.Create(factories.User.State(factories.ForProperty(prop)))
	attachMembership(t, client, prop, manager, managerRole)

	// Manager lacks guests.anonymize (Owner-only), so inviting someone with the Owner role is refused.
	client.ActingAs(&manager).From("/p/"+prop.Code+"/settings/staff").
		Post("/p/"+prop.Code+"/settings/invitations", url.Values{
			"email":   {"escalate@roommah.test"},
			"role_id": {itoa(ownerRole.ID)},
		}).AssertInvalid("role_id")
}
