package onboarding_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/tests"
)

func TestOwnerCanPlanChannelsDuringSetupWithoutCreatingConnections(t *testing.T) {
	client := tests.New(t)
	prop, owner := readyOnboarding(t, client, models.PropertyPendingApproval)
	step := "/p/" + prop.Code + "/onboarding/channels"
	client.ActingAs(&owner).From(step).
		Post(step, url.Values{"intent": {"complete"}, "channels[]": {"unsupported"}}).AssertInvalid("channels")
	client.ActingAs(&owner).Post(step, url.Values{"intent": {"complete"}, "channels[]": {"airbnb", "agoda"}}).
		AssertRedirect("/p/" + prop.Code + "/onboarding")
	client.ActingAs(&owner).Get(step).AssertInertia("Onboarding/Step").AssertProp("step.complete", true)
	client.AssertDatabaseHas("property_onboarding_channels", db.Values{"property_id": prop.ID, "channel_code": "airbnb", "selected": true})
	client.AssertDatabaseHas("property_onboarding_channels", db.Values{"property_id": prop.ID, "channel_code": "agoda", "selected": true})
	client.AssertDatabaseCount("channel_connections", 0)

	client.ActingAs(&owner).Post(step, url.Values{"intent": {"skip"}}).AssertRedirect("/p/" + prop.Code + "/onboarding")
	client.ActingAs(&owner).Get(step).AssertInertia("Onboarding/Step").AssertProp("step.skipped", true)
	client.AssertDatabaseMissing("property_onboarding_channels", db.Values{"property_id": prop.ID, "selected": true})
}
