package platform_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/feature"

	"app/database/factories"
	"app/features"
	"app/tests"
)

func TestAdminTogglesFeatureFlagsPerPropertyAndLogsActivity(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	propA := client.Create(factories.Property)
	propB := client.Create(factories.Property)

	activeA, err := feature.For(&propA).Active(client.Context(), features.ChannelManager)
	if err != nil || activeA {
		t.Fatalf("expected channel-manager off by default, got active=%v err=%v", activeA, err)
	}

	urlA := fmt.Sprintf("/admin/properties/%s/features/channel-manager", propA.Code)
	client.ActingAs(&admin).From("/admin/settings").Put(urlA, url.Values{"active": {"true"}}).AssertRedirect("/admin/settings")

	activeA, _ = feature.For(&propA).Active(client.Context(), features.ChannelManager)
	activeB, _ := feature.For(&propB).Active(client.Context(), features.ChannelManager)
	if !activeA || activeB {
		t.Fatalf("expected propA=true propB=false, got propA=%v propB=%v", activeA, activeB)
	}
	client.AssertDatabaseHas("activity_logs", db.Values{
		"property_id": propA.ID,
		"causer_id":   admin.ID,
		"event":       "feature.activated",
	})

	// Repeat activation writes no duplicate activity log.
	client.ActingAs(&admin).From("/admin/settings").Put(urlA, url.Values{"active": {"true"}}).AssertRedirect("/admin/settings")
	client.AssertDatabaseCount("activity_logs", 1)

	// Deactivate logs feature.deactivated.
	client.ActingAs(&admin).From("/admin/settings").Put(urlA, url.Values{"active": {"false"}}).AssertRedirect("/admin/settings")
	activeA, _ = feature.For(&propA).Active(client.Context(), features.ChannelManager)
	if activeA {
		t.Fatal("expected channel-manager deactivated on propA")
	}
	client.AssertDatabaseHas("activity_logs", db.Values{
		"property_id": propA.ID,
		"event":       "feature.deactivated",
	})

	// Unknown feature returns 404.
	client.ActingAs(&admin).Put(fmt.Sprintf("/admin/properties/%s/features/does-not-exist", propA.Code), url.Values{"active": {"true"}}).AssertNotFound()
}

func TestFeaturesPageSendsDoorLockProvidersAndBookingModeOnlyForFeaturesThatAreOn(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	prop := client.Create(factories.Property)
	page := "/admin/properties/" + prop.Code + "/features"
	as := client.ActingAs(&admin)

	as.Get(page).AssertOK().AssertInertia("Admin/PropertyFeatures").AssertProp("doorLocks", nil).AssertProp("bookingMode", "")

	if err := feature.For(&prop).Activate(client.Context(), features.DoorLocks); err != nil {
		t.Fatal(err)
	}
	as.From(page).Put("/admin/properties/"+prop.Code+"/door-lock-providers", url.Values{"ttlock": {"false"}, "elock": {"true"}}).AssertRedirect(page)
	as.Get(page).AssertProp("doorLocks.ttlock", false).AssertProp("doorLocks.elock", true)
}
