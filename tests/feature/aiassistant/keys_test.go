package aiassistant_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"

	"app/actions/aiassistant"
	"app/actions/core"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/notifications"
	"app/tests"
	"app/tests/fixtures"
)

func TestAIKeyRoutesRequireFeaturePermissionAndPropertyScope(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	base := "/p/" + prop.Code + "/settings/ai-assistant"

	client.ActingAs(&owner).Get(base).AssertNotFound()
	client.ActingAs(&owner).Put(base+"/key", url.Values{"key": {"sk-test-1234"}}).AssertNotFound()
	client.ActingAs(&owner).Put(base+"/monthly-cap", url.Values{"cap_usd": {"20"}}).AssertNotFound()

	f := aiSetup(t, true)
	staff := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleOperations)
	fBase := "/p/" + f.prop.Code + "/settings/ai-assistant"
	f.client.ActingAs(&staff).Get(fBase).AssertForbidden()
	f.client.ActingAs(&staff).Delete(fBase + "/key").AssertForbidden()

	other := f.client.Create(factories.Property)
	if err := feature.For(&other).Activate(f.client.Context(), features.AiAssistant); err != nil {
		t.Fatal(err)
	}
	f.client.ActingAs(&f.owner).Get("/p/" + other.Code + "/settings/ai-assistant").AssertNotFound()
}

func TestSaveAIKeyEncryptsTestsAndMasksKey(t *testing.T) {
	f := aiSetup(t, true)
	f.http.Respond("api.openai.com/v1/responses", httpclienttest.JSON(map[string]any{"id": "resp_1", "output_text": "OK"}))
	base := "/p/" + f.prop.Code + "/settings/ai-assistant"

	f.client.ActingAs(&f.owner).From(base).Put(base+"/key", url.Values{"key": {" sk-proj-secret-a1b2 "}}).
		AssertRedirectBack()

	setting, err := core.EnsurePropertySettings(f.client.Context(), f.prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	if setting.AIOpenAIKeyEncrypted == nil || strings.Contains(*setting.AIOpenAIKeyEncrypted, "sk-proj") {
		t.Fatalf("expected encrypted key, got %v", setting.AIOpenAIKeyEncrypted)
	}
	plain, err := crypt.DecryptString(f.client.Context(), *setting.AIOpenAIKeyEncrypted)
	if err != nil || plain != "sk-proj-secret-a1b2" {
		t.Fatalf("expected decrypted key sk-proj-secret-a1b2, got %q (%v)", plain, err)
	}
	if setting.AIKeyStatus == nil || *setting.AIKeyStatus != models.AIKeyWorking || setting.AIKeyCheckedAt == nil {
		t.Fatalf("expected working key status with checked timestamp, got %+v", setting.AIKeyStatus)
	}

	f.http.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost &&
			req.HasHeader("Authorization", "Bearer sk-proj-secret-a1b2") &&
			req.Data()["store"] == false
	})

	resp := f.client.ActingAs(&f.owner).Get(base).AssertOK()
	resp.AssertInertia("Settings/AiAssistantGeneral").
		AssertProp("settings.hasKey", true).
		AssertProp("status.maskedKey", "sk-…a1b2").
		AssertProp("status.keyStatus.value", "working")
	resp.AssertDontSee("sk-proj-secret").AssertDontSee(*setting.AIOpenAIKeyEncrypted)

	activity, err := model.Query[models.ActivityLog]().WhereEq("event", "ai-assistant.key-saved").First(f.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if activity.Properties != nil {
		rawProps, _ := json.Marshal(activity.Properties)
		if strings.Contains(string(rawProps), "sk-proj") {
			t.Fatal("activity log must never store the OpenAI key")
		}
	}
}

func TestRefusedKeyIsSavedAsFailing(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   map[string]any
	}{
		{
			name:   "wrong key 401",
			status: 401,
			body:   map[string]any{"error": map[string]any{"type": "invalid_request_error", "code": "invalid_api_key"}},
		},
		{
			name:   "no credit 429 insufficient_quota",
			status: 429,
			body:   map[string]any{"error": map[string]any{"type": "insufficient_quota", "code": "insufficient_quota"}},
		},
		{
			name:   "payment required 402",
			status: 402,
			body:   map[string]any{"error": map[string]any{"type": "billing_error"}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := aiSetup(t, true)
			f.http.Respond("api.openai.com/v1/responses", httpclienttest.JSON(tc.body).WithStatus(tc.status))
			base := "/p/" + f.prop.Code + "/settings/ai-assistant"

			f.client.ActingAs(&f.owner).From(base).Put(base+"/key", url.Values{"key": {"sk-proj-hotel-9z8y"}}).AssertRedirectBack()

			setting, err := core.EnsurePropertySettings(f.client.Context(), f.prop.ID)
			if err != nil {
				t.Fatal(err)
			}
			if setting.AIKeyStatus == nil || *setting.AIKeyStatus != models.AIKeyFailing {
				t.Fatalf("expected failing key status, got %v", setting.AIKeyStatus)
			}
			f.http.AssertSent(func(req *httpclienttest.Request) bool {
				return req.HasHeader("Authorization", "Bearer sk-proj-hotel-9z8y")
			})
		})
	}
}

func TestUnreachableOpenAIKeepsKeyUntested(t *testing.T) {
	f := aiSetup(t, true)
	f.http.Respond("api.openai.com/v1/responses", httpclienttest.FailedConnection())
	base := "/p/" + f.prop.Code + "/settings/ai-assistant"

	f.client.ActingAs(&f.owner).From(base).Put(base+"/key", url.Values{"key": {"sk-proj-hotel-9z8y"}}).AssertRedirectBack()

	setting, err := core.EnsurePropertySettings(f.client.Context(), f.prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !aiassistant.HasKey(&setting) {
		t.Fatal("expected key to be saved even when OpenAI is unreachable")
	}
	if setting.AIKeyStatus != nil {
		t.Fatalf("expected nil key status when unreachable, got %v", *setting.AIKeyStatus)
	}
}

func TestRetestingFailingKeyMarksWorking(t *testing.T) {
	f := aiSetup(t, true)
	seedKey(t, f.client, f.prop, "sk-proj-fixed-1234", new(models.AIKeyFailing))
	f.http.Respond("api.openai.com/v1/responses", httpclienttest.JSON(map[string]any{"id": "resp_ok"}))
	base := "/p/" + f.prop.Code + "/settings/ai-assistant"

	f.client.ActingAs(&f.owner).From(base).Post(base+"/key/test", url.Values{}).AssertRedirectBack()

	setting, err := core.EnsurePropertySettings(f.client.Context(), f.prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	if setting.AIKeyStatus == nil || *setting.AIKeyStatus != models.AIKeyWorking {
		t.Fatalf("expected working after retest, got %v", setting.AIKeyStatus)
	}
}

func TestKeyCheckCannotRestoreRemovedKey(t *testing.T) {
	f := aiSetup(t, true)
	ctx := f.client.Context()
	seedKey(t, f.client, f.prop, "sk-old-test-1234", nil)
	f.http.Respond("api.openai.com/v1/responses", httpclienttest.AnswerFunc(func(_ *httpclienttest.Request) httpclienttest.Answer {
		if removed, err := aiassistant.RemoveKey(ctx, &f.owner, &f.prop); err != nil || !removed {
			t.Fatalf("remove key during verification: %v", err)
		}
		return httpclienttest.JSON(map[string]any{"id": "resp_ok"})
	}))

	status, err := aiassistant.TestKey(ctx, &f.prop)
	if err != nil || status != nil {
		t.Fatalf("stale key verification returned %v (%v)", status, err)
	}
	setting, err := core.EnsurePropertySettings(ctx, f.prop.ID)
	if err != nil || aiassistant.HasKey(&setting) || setting.AIKeyStatus != nil {
		t.Fatal("verification restored the removed key", err)
	}
	if changed, err := aiassistant.MarkKeyFailing(ctx, &f.prop); err != nil || changed {
		t.Fatal("a property with no OpenAI key cannot be marked failing", err)
	}
}

func TestKeyValidationRequiresSkPrefix(t *testing.T) {
	f := aiSetup(t, true)
	base := "/p/" + f.prop.Code + "/settings/ai-assistant"

	f.client.ActingAs(&f.owner).Put(base+"/key", url.Values{"key": {"AIzaSy-not-openai"}}).
		AssertInvalidMessage("key", "An OpenAI API key starts with sk-.")

	f.http.AssertNothingSent()
	setting, err := core.EnsurePropertySettings(f.client.Context(), f.prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	if aiassistant.HasKey(&setting) {
		t.Fatal("expected invalid key not to be saved")
	}
}

func TestRemoveAIKeyTurnsPlacesOffAndLogs(t *testing.T) {
	f := aiSetup(t, true)
	seedScope(t, f.client, f.prop, models.AIScopeStaff, true, true)
	seedKey(t, f.client, f.prop, "sk-test-remove-1234", new(models.AIKeyWorking))

	on, err := aiassistant.IsOn(f.client.Context(), &f.prop, models.AIScopeStaff)
	if err != nil || !on {
		t.Fatalf("expected Staff scope to be on before key removal, got %v (%v)", on, err)
	}

	base := "/p/" + f.prop.Code + "/settings/ai-assistant"
	f.client.ActingAs(&f.owner).From(base).Delete(base + "/key").AssertRedirectBack()

	setting, err := core.EnsurePropertySettings(f.client.Context(), f.prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	if aiassistant.HasKey(&setting) || setting.AIKeyStatus != nil {
		t.Fatal("expected key and status cleared on removal")
	}
	on, err = aiassistant.IsOn(f.client.Context(), &f.prop, models.AIScopeStaff)
	if err != nil || on {
		t.Fatalf("expected Staff scope off after key removal, got %v (%v)", on, err)
	}
	f.client.AssertDatabaseHas("activity_logs", db.Values{"event": "ai-assistant.key-removed", "property_id": f.prop.ID})

	f.client.ActingAs(&f.owner).Get(base+"/places").AssertOK().
		AssertInertia("Settings/AiAssistantPlaces").
		AssertProp("settings.hasKey", false)
}

func TestMonthlyCapSavedInUSDAndClearedWhenBlank(t *testing.T) {
	f := aiSetup(t, true)
	base := "/p/" + f.prop.Code + "/settings/ai-assistant"

	f.client.ActingAs(&f.owner).From(base).Put(base+"/monthly-cap", url.Values{"cap_usd": {"20.50"}}).AssertRedirectBack()
	setting, err := core.EnsurePropertySettings(f.client.Context(), f.prop.ID)
	if err != nil || setting.AIMonthlyCapMicros == nil || *setting.AIMonthlyCapMicros != 20_500_000 {
		t.Fatalf("expected 20500000 micros, got %v (%v)", setting.AIMonthlyCapMicros, err)
	}

	f.client.ActingAs(&f.owner).Get(base).AssertOK().
		AssertInertia("Settings/AiAssistantGeneral").
		AssertProp("settings.capUsd", "20.50").
		AssertProp("status.keyStatus.value", "none")

	f.client.ActingAs(&f.owner).From(base).Put(base+"/monthly-cap", url.Values{"cap_usd": {""}}).AssertRedirectBack()
	setting, err = core.EnsurePropertySettings(f.client.Context(), f.prop.ID)
	if err != nil || setting.AIMonthlyCapMicros != nil {
		t.Fatalf("expected nil cap when cleared, got %v (%v)", setting.AIMonthlyCapMicros, err)
	}

	f.client.ActingAs(&f.owner).Put(base+"/monthly-cap", url.Values{"cap_usd": {"0"}}).
		AssertInvalid("cap_usd")
}

func TestStatusRailShowsPlacesAndMonthlySpendAcrossTabs(t *testing.T) {
	f := aiSetup(t, true)
	seedKey(t, f.client, f.prop, "sk-test-rail-1234", new(models.AIKeyWorking))
	if _, err := aiassistant.SetMonthlyCap(f.client.Context(), &f.owner, &f.prop, new(int64(20_000_000))); err != nil {
		t.Fatal(err)
	}
	seedScope(t, f.client, f.prop, models.AIScopeStaff, true, true)
	seedScope(t, f.client, f.prop, models.AIScopeAPI, true, false)

	thread := seedThread(t, f.client, f.prop, models.AIPlaceStaff, nil)
	turn1 := models.AITurn{
		PropertyID: f.prop.ID, AIThreadID: thread.ID, Model: "gpt-6-luna",
		CostMicros: 12_400_000, Outcome: models.AIOutcomeAnswered, CreatedAt: time.Date(2026, 10, 5, 10, 0, 0, 0, time.UTC),
	}
	turnPrev := models.AITurn{
		PropertyID: f.prop.ID, AIThreadID: thread.ID, Model: "gpt-6-luna",
		CostMicros: 9_000_000, Outcome: models.AIOutcomeAnswered, CreatedAt: time.Date(2026, 9, 30, 12, 0, 0, 0, time.UTC),
	}
	if err := model.Create(f.client.Context(), &turn1); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(f.client.Context(), &turnPrev); err != nil {
		t.Fatal(err)
	}

	base := "/p/" + f.prop.Code + "/settings/ai-assistant"
	for _, suffix := range []string{"", "/places", "/capabilities", "/usage"} {
		f.client.ActingAs(&f.owner).Get(base+suffix).AssertOK().
			AssertProp("status.placesOn", 1).
			AssertProp("status.placesTotal", 1).
			AssertProp("status.chatApiAllowed", true).
			AssertProp("status.chatApiConnections", 0).
			AssertProp("status.spentUsd", "12.40").
			AssertProp("status.capUsd", "20.00").
			AssertProp("status.capPercent", 62)
	}
}

func TestMarkAIKeyFailingNotifiesSettingsManagersOnce(t *testing.T) {
	f := aiSetup(t, true)
	notifs := notificationtest.New(f.client)
	seedKey(t, f.client, f.prop, "sk-test-fail-1234", new(models.AIKeyWorking))
	ops := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleOperations)

	first, err := aiassistant.MarkKeyFailing(f.client.Context(), &f.prop)
	if err != nil || !first {
		t.Fatalf("expected first MarkKeyFailing to return true, got %v (%v)", first, err)
	}
	second, err := aiassistant.MarkKeyFailing(f.client.Context(), &f.prop)
	if err != nil || second {
		t.Fatalf("expected second MarkKeyFailing to return false, got %v (%v)", second, err)
	}

	f.client.AssertDatabaseHas("staff_notifications", db.Values{
		"property_id":       f.prop.ID,
		"user_id":           f.owner.ID,
		"notification_type": string(models.NotifAIKeyFailing),
		"action_url":        "/p/" + f.prop.Code + "/settings/ai-assistant",
	})
	f.client.AssertDatabaseMissing("staff_notifications", db.Values{
		"user_id":           ops.ID,
		"notification_type": string(models.NotifAIKeyFailing),
	})
	notifs.AssertSentTo(&f.owner, func(s notificationtest.Sent[notifications.AIKeyFailing]) bool {
		return s.Notification.ActionURL == "/p/"+f.prop.Code+"/settings/ai-assistant"
	})
}
