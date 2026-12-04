package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminCanAccessPlatformSettingsAndNonAdminsGetNotFound(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	staff := client.Create(factories.User.State(factories.ForProperty(prop)))
	admin := client.Create(factories.User.State(factories.Admin))

	client.Get("/admin/settings").AssertRedirect("/login")
	client.ActingAs(&staff).Get("/admin/settings").AssertNotFound()
	client.ActingAs(&admin).Get("/admin/settings").AssertOK().AssertInertia("Admin/Settings")
}

func TestAdminLoginRedirectsToAdminSettings(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	client.Post("/login", url.Values{
		"email":    {admin.Email},
		"password": {"password"},
	}).AssertRedirect("/admin/settings")
}

func TestDeactivatedStaffCannotLogInAndIsLoggedOutOnNextRequest(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	deactivated := client.Create(factories.User.State(factories.ForProperty(prop), factories.Deactivated))

	client.From("/login").Post("/login", url.Values{
		"email":    {deactivated.Email},
		"password": {"password"},
	}).AssertRedirect("/login").AssertInvalid("email")

	// A signed-in staff user who gets deactivated is logged out on their next request.
	staff := client.Create(factories.User.State(factories.ForProperty(prop)))
	tests.TrustBrowser(t, client, staff)
	client.Post("/login", url.Values{
		"email":    {staff.Email},
		"password": {"password"},
	}).AssertRedirect("/p/" + prop.Code + "/stays")

	_, err := db.Exec(client.Context(), "update users set deactivated_at = now() where id = ?", staff.ID)
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/p/" + prop.Code + "/stays").AssertRedirect("/login").AssertGuest()
}

func TestUpdatingPlatformSettingsLogsDiffAndNoOpWritesNoActivity(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).Put("/admin/settings", url.Values{
		"require_go_live_approval": {"true"},
		"media_disk":               {"r2"},
	}).AssertRedirect("/admin/settings")

	settings, err := model.Find[models.PlatformSetting](client.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if !settings.RequireGoLiveApproval || settings.MediaDisk != models.MediaDiskR2 {
		t.Fatalf("unexpected settings after update: %+v", settings)
	}
	client.AssertDatabaseCount("activity_logs", 1)
	client.AssertDatabaseHas("activity_logs", db.Values{
		"causer_id": admin.ID,
		"event":     "platform_settings.updated",
	})

	// Saving identical values writes no second activity log entry.
	client.ActingAs(&admin).Put("/admin/settings", url.Values{
		"require_go_live_approval": {"true"},
		"media_disk":               {"r2"},
	}).AssertRedirect("/admin/settings")

	client.AssertDatabaseCount("activity_logs", 1)
}
