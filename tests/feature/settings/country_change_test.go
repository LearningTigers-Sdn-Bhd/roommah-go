package settings_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/actions/onboarding"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestCountryChangeRequiresConfirmationAndResetsCountryBoundSetup(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, err := onboarding.CreateProperty(ctx, nil, onboarding.CreatePropertyInput{Name: "Seaside Home"})
	if err != nil {
		t.Fatal(err)
	}
	owner := client.Create(factories.OwnerOf(prop))
	kind, err := inventory.CreateUnitType(ctx, &prop, &owner, inventory.UnitTypeInput{Name: "Studio", MaxAdults: 2, BaseOccupancy: 2})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := inventory.CreateRatePlan(ctx, &prop, &owner, inventory.RatePlanInput{
		Name: "Standard", NightlyRate: numeric.MustParse("250.00"), UnitTypeIDs: []int64{kind.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	path := "/p/" + prop.Code + "/settings/country"
	client.ActingAs(&owner).Get(path).AssertOK().AssertInertia("Settings/Country").AssertProp("preview.started", true)
	form := url.Values{"country_code": {"SG"}}
	client.ActingAs(&owner).From(path).Put(path, form).AssertInvalid("confirm_country_change")
	client.AssertDatabaseHas("properties", db.Values{"id": prop.ID, "country_code": "MY", "currency": "MYR"})
	form.Set("confirm_country_change", "true")
	client.ActingAs(&owner).Put(path, form).AssertRedirect(path)
	client.AssertDatabaseHas("properties", db.Values{"id": prop.ID, "country_code": "SG", "currency": "SGD"})
	client.AssertDatabaseHas("property_settings", db.Values{"property_id": prop.ID, "time_zone": "Asia/Singapore"})
	client.AssertDatabaseHas("rate_plans", db.Values{"id": plan.ID, "nightly_rate": "0.00"})
	client.AssertDatabaseHas("unit_types", db.Values{"id": kind.ID, "name": "Studio"})
	client.AssertDatabaseMissing("taxes", db.Values{"property_id": prop.ID, "code": "SST"})
	client.AssertDatabaseMissing("transaction_codes", db.Values{"property_id": prop.ID, "system_key": "tourism_tax"})
	client.AssertDatabaseHas("payment_methods", db.Values{"property_id": prop.ID, "type": models.MethodCash})
}

func TestCountryChangeLeavesLiveAndPendingPropertiesLocked(t *testing.T) {
	client := tests.New(t)
	for _, status := range []models.PropertyStatus{models.PropertyLive, models.PropertyPendingApproval} {
		prop := client.Create(factories.Property, func(p *models.Property) { p.Status = status })
		owner := client.Create(factories.OwnerOf(prop))
		path := "/p/" + prop.Code + "/settings/country"
		client.ActingAs(&owner).Get(path).AssertOK().AssertInertia("Settings/Country").AssertProp("preview.locked", true)
		client.ActingAs(&owner).Put(path, url.Values{"country_code": {"TH"}, "confirm_country_change": {"true"}}).AssertForbidden()
		client.AssertDatabaseHas("properties", db.Values{"id": prop.ID, "country_code": "MY"})
	}
}

func TestOnlyThePropertyOwnerCanOpenOrChangeTheCountry(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property, func(p *models.Property) { p.Status = models.PropertyOnboarding })
	manager := fixtures.CreateStaffWithRole(t, client, prop, models.RoleManager)
	path := "/p/" + prop.Code + "/settings/country"
	client.ActingAs(&manager).Get(path).AssertForbidden()
	client.ActingAs(&manager).Put(path, url.Values{"country_code": {"SG"}, "confirm_country_change": {"true"}}).AssertForbidden()
	client.AssertDatabaseHas("properties", db.Values{"id": prop.ID, "country_code": "MY"})
}
