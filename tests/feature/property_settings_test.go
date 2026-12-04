package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPropertyCodeCounterIssuesSequentialCodesPerPrefix(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	first, err := actions.IssuePropertyCode(ctx, "RM")
	if err != nil {
		t.Fatal(err)
	}
	second, err := actions.IssuePropertyCode(ctx, "RM")
	if err != nil {
		t.Fatal(err)
	}
	partner, err := actions.IssuePropertyCode(ctx, "AS")
	if err != nil {
		t.Fatal(err)
	}

	if first != "RM1101" || second != "RM1102" || partner != "AS1101" {
		t.Fatalf("got codes %s, %s, %s; want RM1101, RM1102, AS1101", first, second, partner)
	}
}

func TestAdminCreatesSuspendsAndReactivatesProperty(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).Post("/admin/properties", url.Values{
		"name":         {"Mont Kiara Loft"},
		"country_code": {"MY"},
		"currency":     {"MYR"},
	}).AssertRedirect("/admin/properties")

	prop, err := model.Query[models.Property]().WhereEq("name", "Mont Kiara Loft").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if prop.Code != "RM1101" || prop.Status != models.PropertyOnboarding {
		t.Fatalf("got code=%s status=%s, want RM1101 onboarding", prop.Code, prop.Status)
	}

	client.AssertDatabaseHas("property_settings", db.Values{
		"property_id":   prop.ID,
		"time_zone":     "Asia/Kuala_Lumpur",
		"check_in_time": "15:00",
	})

	// Suspend remembers previous status and reactivate restores it.
	client.ActingAs(&admin).Post("/admin/properties/"+prop.Code+"/suspensions", nil).AssertRedirect("/admin/properties")
	client.AssertDatabaseHas("properties", db.Values{"id": prop.ID, "status": "suspended", "suspended_from_status": "onboarding"})

	client.ActingAs(&admin).Delete("/admin/properties/" + prop.Code + "/suspensions").AssertRedirect("/admin/properties")
	client.AssertDatabaseHas("properties", db.Values{"id": prop.ID, "status": "onboarding"})
}

func TestStaffCanEditPropertySettingsAndSeedDefaultsIsIdempotent(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	staff := client.Create(factories.User.State(factories.ForProperty(prop)))

	settingsURL := "/p/" + prop.Code + "/settings/property"
	client.ActingAs(&staff).Get(settingsURL).AssertOK().AssertInertia("Settings/Property")

	client.ActingAs(&staff).Put(settingsURL, url.Values{
		"name":           {"Updated Orchid Suites"},
		"city":           {"Kuala Lumpur"},
		"contact_email":  {"hello@orchid.test"},
		"check_in_time":  {"14:00"},
		"check_out_time": {"12:00"},
		"weekend_nights": {"sat_sun"},
		"default_locale": {"ms"},
	}).AssertRedirect(settingsURL)

	// Re-running SeedPropertyDefaults keeps edited settings intact.
	if err := actions.SeedPropertyDefaults(client.Context(), &prop); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("properties", db.Values{"id": prop.ID, "name": "Updated Orchid Suites", "city": "Kuala Lumpur"})
	client.AssertDatabaseHas("property_settings", db.Values{
		"property_id":    prop.ID,
		"check_in_time":  "14:00",
		"check_out_time": "12:00",
		"weekend_nights": "sat_sun",
		"default_locale": "ms",
	})
}
