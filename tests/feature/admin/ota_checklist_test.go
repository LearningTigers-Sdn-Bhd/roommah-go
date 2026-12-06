package admin_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestOTAChecklistRequiresHostConnectionAndAdminVerification(t *testing.T) {
	client := tests.New(t)
	property := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(property))
	admin := client.Create(factories.User.State(factories.Admin))
	other := client.Create(factories.Property)
	guestOwner := client.Create(factories.OwnerOf(other))
	hostPath := "/p/" + property.Code + "/settings/ota-checklist"
	adminPath := "/admin/properties/" + property.Code + "/ota-checklist"

	client.ActingAs(&guestOwner).Put(hostPath+"/airbnb", url.Values{"status": {"requested"}}).AssertNotFound()
	client.ActingAs(&owner).Get(hostPath).AssertOK().AssertInertia("Settings/OTAChecklist")
	client.ActingAs(&owner).From(hostPath).Put(hostPath+"/airbnb", url.Values{"status": {"verified"}}).AssertInvalid("status")
	client.ActingAs(&owner).Put(hostPath+"/airbnb", url.Values{"status": {"requested"}, "notes": {"Owner will connect the listing."}}).AssertRedirect(hostPath)
	client.ActingAs(&admin).From(adminPath).Put(adminPath+"/airbnb", nil).AssertInvalid("status")
	client.ActingAs(&owner).Put(hostPath+"/airbnb", url.Values{"status": {"host_connected"}, "notes": {"Listing linked in Channex."}}).AssertRedirect(hostPath)
	client.ActingAs(&owner).Put(adminPath+"/airbnb", nil).AssertNotFound()
	client.ActingAs(&admin).Put(adminPath+"/airbnb", nil).AssertRedirect(adminPath)
	client.AssertDatabaseHas("property_onboarding_channels", db.Values{
		"property_id": property.ID, "channel_code": "airbnb", "connection_status": "verified", "processed_by": admin.ID,
	})
	client.AssertDatabaseHas("activity_logs", db.Values{"event": "ota-checklist.verified", "property_id": property.ID, "causer_id": admin.ID})
}
