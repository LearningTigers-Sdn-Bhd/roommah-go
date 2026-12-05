package feature_test

import (
	"testing"

	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminOnboardingBoardFiltersByStageAndShowsProgress(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	prop, owner := readyOnboarding(t, client, models.PropertyOnboarding)
	submitGoLive(t, client, prop, owner)
	setupProperty(client, models.PropertyRejected)
	admin := client.Create(factories.User.State(factories.Admin))

	client.Get("/admin/onboarding").AssertRedirect("/login")
	client.ActingAs(&owner).Get("/admin/onboarding").AssertForbidden()
	client.ActingAs(&admin).Get("/admin/onboarding?stage=unknown").AssertNotFound()
	client.ActingAs(&admin).Get("/admin/onboarding?stage=pending_approval").
		AssertInertia("Admin/Onboarding").
		AssertProp("rows.0.code", prop.Code).
		AssertProp("rows.0.progress", 100).
		AssertProp("rows.0.review_url", "/admin/properties/"+prop.Code+"/go-live")
}
