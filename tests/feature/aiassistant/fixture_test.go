package aiassistant_test

import (
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/feature"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions/core"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests"
)

type aiFixture struct {
	client *laraveltest.Client
	http   *httpclienttest.Fake
	prop   models.Property
	owner  models.User
	admin  models.User
}

func aiSetup(t *testing.T, releaseExperimental bool) aiFixture {
	t.Helper()
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 10, 15, 6, 0, 0, 0, time.UTC))
	http := httpclienttest.New(client).PreventStrayRequests()

	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	admin := client.Create(factories.User.State(factories.Admin))
	ctx := client.Context()

	if err := feature.For(&prop).Activate(ctx, features.AiAssistant); err != nil {
		t.Fatal(err)
	}
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	setting.TimeZone = "Asia/Kuala_Lumpur"
	if err := model.Save(ctx, &setting); err != nil {
		t.Fatal(err)
	}

	if releaseExperimental {
		setExperimentalPlaces(t, client, true, true)
	}

	return aiFixture{client: client, http: http, prop: prop, owner: owner, admin: admin}
}

func setExperimentalPlaces(t *testing.T, client *laraveltest.Client, bookingWebsite, staffHelper bool) {
	t.Helper()
	_, _, err := core.UpdatePlatformSettings(client.Context(), nil, core.UpdatePlatformSettingsInput{
		AIBookingWebsiteEnabled: &bookingWebsite,
		AIStaffHelperEnabled:    &staffHelper,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func seedScope(t *testing.T, client *laraveltest.Client, prop models.Property, scope models.AIScope, allowed, enabled bool) models.PropertyAIScope {
	t.Helper()
	row := models.PropertyAIScope{
		PropertyID: prop.ID,
		Scope:      scope,
		Allowed:    allowed,
		Enabled:    enabled,
	}
	if err := model.Create(client.Context(), &row); err != nil {
		t.Fatal(err)
	}
	return row
}

func seedKey(t *testing.T, client *laraveltest.Client, prop models.Property, rawKey string, status *models.AIKeyStatus) {
	t.Helper()
	ctx := client.Context()
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	enc, err := crypt.EncryptString(ctx, rawKey)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	setting.AIOpenAIKeyEncrypted = &enc
	setting.AIKeyStatus = status
	if status != nil {
		setting.AIKeyCheckedAt = &now
	}
	if err := model.Save(ctx, &setting); err != nil {
		t.Fatal(err)
	}
}

func seedThread(t *testing.T, client *laraveltest.Client, prop models.Property, place models.AIPlace, lang *string) models.AIThread {
	t.Helper()
	thread := models.AIThread{
		PropertyID:    prop.ID,
		Place:         place,
		Status:        models.AIThreadOpen,
		Language:      lang,
		LastMessageAt: date.Now(client.Context()),
	}
	if err := model.Create(client.Context(), &thread); err != nil {
		t.Fatal(err)
	}
	return thread
}
