package onboarding_test

import (
	"testing"

	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestOnboardingTestDriveIsOwnerScopedAndReadOnly(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	prop := fixtures.SetupProperty(client, models.PropertyOnboarding)
	owner := client.Create(factories.OwnerOf(prop))
	other := fixtures.SetupProperty(client, models.PropertyOnboarding)
	staff := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOperations)

	path := "/p/" + prop.Code + "/onboarding/test-drive"
	client.Get(path).AssertRedirect("/login")
	client.ActingAs(&staff).Get(path).AssertForbidden()
	client.ActingAs(&owner).Get("/p/" + other.Code + "/onboarding/test-drive").AssertNotFound()
	client.ActingAs(&owner).Get(path).AssertOK().AssertInertia("Onboarding/TestDrive").
		AssertProp("sample.reference", "SAMPLE-1001").
		AssertProp("sample.balance", "520.00")
	client.ActingAs(&owner).PostJSON(path, map[string]any{"intent": "complete"}).AssertNotFound()

	client.AssertDatabaseCount("stays", 0)
	client.AssertDatabaseCount("folios", 0)
	client.AssertDatabaseCount("payments", 0)
	client.AssertDatabaseCount("property_onboarding_steps", 0)
	emails.AssertNothingSent()
}
