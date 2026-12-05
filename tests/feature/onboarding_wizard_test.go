package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions/ledger"
	"app/actions/onboarding"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOnboardingResumesFromSavedSettings(t *testing.T) {
	client := tests.New(t)
	prop := setupProperty(client, models.PropertyPendingApproval)
	owner := client.Create(factories.OwnerOf(prop))
	base := "/p/" + prop.Code
	wizard := base + "/onboarding"

	client.ActingAs(&owner).Get(wizard).AssertRedirect(wizard + "/basics")
	client.ActingAs(&owner).Get(wizard+"/units").AssertInertia("Onboarding/Step").AssertProp("step.locked", true)
	client.ActingAs(&owner).From(wizard+"/unit-types").
		Post(wizard+"/unit-types", url.Values{"intent": {"complete"}}).AssertInvalid("intent")
	client.ActingAs(&owner).From(wizard+"/basics").
		Post(wizard+"/basics", url.Values{"intent": {"complete"}}).AssertInvalid("intent")

	client.ActingAs(&owner).Put(base+"/settings/property", url.Values{
		"name": {"Riverside Stay"}, "property_type": {"homestay"}, "address_line1": {"8 Jalan River"}, "city": {"Kuching"},
		"check_in_time": {"15:00"}, "check_out_time": {"11:00"}, "time_zone": {"Asia/Kuching"},
		"weekend_nights": {"fri_sat"}, "default_locale": {"en"},
	}).AssertRedirect(base + "/settings/property")
	client.ActingAs(&owner).Post(wizard+"/basics", url.Values{"intent": {"complete"}}).AssertRedirect(wizard)
	client.ActingAs(&owner).Get(wizard).AssertRedirect(wizard + "/unit-types")
	client.ActingAs(&owner).Get(wizard+"/unit-types").AssertInertia("Onboarding/Step").AssertProp("progress.percent", 12)

	client.ActingAs(&owner).Post(base+"/unit-types", url.Values{
		"name": {"Studio"}, "max_adults": {"2"}, "base_occupancy": {"2"},
	}).AssertRedirect(base + "/unit-types")
	client.ActingAs(&owner).Post(wizard+"/unit-types", url.Values{"intent": {"complete"}}).AssertRedirect(wizard)
	client.ActingAs(&owner).Get(wizard).AssertRedirect(wizard + "/units")
	client.ActingAs(&owner).Post(wizard+"/door-locks", url.Values{"intent": {"skip"}}).AssertRedirect(wizard)
	client.ActingAs(&owner).Get(wizard+"/door-locks").AssertInertia("Onboarding/Step").AssertProp("step.skipped", true)
}

func TestWizardRequiresOwnerPermissionInTheProperty(t *testing.T) {
	client := tests.New(t)
	prop := setupProperty(client, models.PropertyOnboarding)
	owner := client.Create(factories.OwnerOf(prop))
	other := setupProperty(client, models.PropertyOnboarding)
	staff := client.Create(factories.User.State(factories.ForProperty(prop)))
	role, err := model.Query[models.Role]().WhereEq("property_id", prop.ID).WhereEq("default_role", models.RoleManager).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.PropertyMembership{PropertyID: prop.ID, UserID: staff.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}

	base := "/p/" + prop.Code + "/onboarding"
	client.Get(base).AssertRedirect("/login")
	client.ActingAs(&staff).Get(base).AssertForbidden()
	client.ActingAs(&staff).Get(base + "/basics").AssertForbidden()
	client.ActingAs(&staff).Post(base+"/basics", nil).AssertForbidden()
	client.ActingAs(&owner).Get("/p/" + other.Code + "/onboarding").AssertNotFound()
	client.ActingAs(&owner).Get("/p/" + other.Code + "/onboarding/basics").AssertNotFound()
	client.ActingAs(&owner).Post("/p/"+other.Code+"/onboarding/basics", nil).AssertNotFound()
}

func setupProperty(client *laraveltest.Client, status models.PropertyStatus) models.Property {
	return client.Create(factories.Property.State(func(_ *factory.Faker, prop *models.Property) { prop.Status = status }))
}

func readyOnboarding(t *testing.T, client *laraveltest.Client, status models.PropertyStatus) (models.Property, models.User) {
	t.Helper()
	prop := setupProperty(client, status)
	prop.PropertyType = new(models.PropertyHomestay)
	prop.AddressLine1 = new("8 Jalan River")
	prop.City = new("Kuching")
	if err := model.Save(client.Context(), &prop); err != nil {
		t.Fatal(err)
	}
	if err := ledger.SeedPropertyDefaults(client.Context(), &prop); err != nil {
		t.Fatal(err)
	}
	owner := client.Create(factories.OwnerOf(prop))
	unitType := client.Create(factories.UnitType.For("property", prop))
	client.Create(factories.Unit.For("property", prop).For("unit_type", unitType))
	client.Create(factories.RatePlan.For("property", prop).For("unit_type", unitType))
	for _, key := range []models.OnboardingStep{
		models.OnboardingBasics, models.OnboardingUnitTypes, models.OnboardingUnits, models.OnboardingRates,
		models.OnboardingTaxes, models.OnboardingPayments, models.OnboardingCheckIn, models.OnboardingHouseRules,
		models.OnboardingDoorLocks, models.OnboardingChannels,
	} {
		skip := key == models.OnboardingDoorLocks || key == models.OnboardingChannels
		if err := onboarding.SaveOnboardingStep(client.Context(), &prop, &owner, key, skip, nil); err != nil {
			t.Fatalf("confirm %s: %v", key, err)
		}
	}
	return prop, owner
}
