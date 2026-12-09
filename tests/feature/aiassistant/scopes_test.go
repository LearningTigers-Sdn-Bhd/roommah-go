package aiassistant_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions/aiassistant"
	"app/actions/core"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestSettingsRoutesReturn404WhenFeatureOffAndCheckPermissions(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	base := "/p/" + prop.Code + "/settings/ai-assistant"

	client.ActingAs(&owner).Get(base).AssertNotFound()
	client.ActingAs(&owner).Get(base + "/places").AssertNotFound()
	client.ActingAs(&owner).Get(base + "/capabilities").AssertNotFound()
	client.ActingAs(&owner).PutJSON(base+"/scopes", map[string]any{"scopes": map[string]bool{"staff": true}}).AssertNotFound()
	client.ActingAs(&owner).Put(base+"/handover-message", url.Values{"handover_message": {"Hi"}}).AssertNotFound()

	f := aiSetup(t, true)
	staff := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleOperations)
	fBase := "/p/" + f.prop.Code + "/settings/ai-assistant"
	f.client.ActingAs(&staff).Get(fBase + "/places").AssertForbidden()

	other := f.client.Create(factories.Property)
	if err := feature.For(&other).Activate(f.client.Context(), features.AiAssistant); err != nil {
		t.Fatal(err)
	}
	f.client.ActingAs(&f.owner).Get("/p/" + other.Code + "/settings/ai-assistant/places").AssertNotFound()
}

func TestTabsShowOnlyAllowedScopesWithRequiredFeatures(t *testing.T) {
	f := aiSetup(t, true)
	seedScope(t, f.client, f.prop, models.AIScopeStaff, true, false)
	seedScope(t, f.client, f.prop, models.AIScopeHowTo, true, true)
	seedScope(t, f.client, f.prop, models.AIScopeBookingEngine, true, true) // BookingEngine feature off -> hidden
	seedScope(t, f.client, f.prop, models.AIScopeUnitQuotes, false, false)  // not allowed -> hidden
	base := "/p/" + f.prop.Code + "/settings/ai-assistant"

	f.client.ActingAs(&f.owner).Get(base+"/places").AssertOK().
		AssertInertia("Settings/AiAssistantPlaces").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("settings.scopes", 1) }).
		AssertProp("settings.scopes.0.scope", "staff").
		AssertProp("settings.scopes.0.enabled", false)

	f.client.ActingAs(&f.owner).Get(base+"/capabilities").AssertOK().
		AssertInertia("Settings/AiAssistantCapabilities").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("settings.scopes", 1) }).
		AssertProp("settings.scopes.0.scope", "how-to").
		AssertProp("settings.scopes.0.note", "Works only while Staff (Ask Roommah) is on.")

	f.client.ActingAs(&f.owner).Get(base).AssertOK().
		AssertInertia("Settings/AiAssistantGeneral").
		AssertProp("settings.handoverMessage", nil).
		AssertProp("settings.defaultHandoverMessage", aiassistant.DefaultHandoverMessage)
}

func TestPropertyEnablesAndDisablesAllowedScopes(t *testing.T) {
	f := aiSetup(t, true)
	staffRow := seedScope(t, f.client, f.prop, models.AIScopeStaff, true, false)
	howToRow := seedScope(t, f.client, f.prop, models.AIScopeHowTo, true, true)
	quotesRow := seedScope(t, f.client, f.prop, models.AIScopeUnitQuotes, false, false)
	base := "/p/" + f.prop.Code + "/settings/ai-assistant"

	f.client.ActingAs(&f.owner).From(base+"/places").PutJSON(base+"/scopes", map[string]any{
		"scopes": map[string]bool{"staff": true, "how-to": false},
	}).AssertRedirectBack()

	refStaff, _ := model.Find[models.PropertyAIScope](f.client.Context(), staffRow.ID)
	refHowTo, _ := model.Find[models.PropertyAIScope](f.client.Context(), howToRow.ID)
	if !refStaff.Enabled || refHowTo.Enabled {
		t.Fatalf("expected staff=true and how-to=false, got %v / %v", refStaff.Enabled, refHowTo.Enabled)
	}
	f.client.AssertDatabaseHas("activity_logs", db.Values{"event": "ai-assistant.scopes-updated", "property_id": f.prop.ID})

	// Refuses unallowed scope atomically without changing allowed scopes.
	f.client.ActingAs(&f.owner).From(base+"/places").PutJSON(base+"/scopes", map[string]any{
		"scopes": map[string]bool{"staff": false, "unit-quotes": true},
	}).AssertRedirectBack()

	refStaff, _ = model.Find[models.PropertyAIScope](f.client.Context(), staffRow.ID)
	refQuotes, _ := model.Find[models.PropertyAIScope](f.client.Context(), quotesRow.ID)
	if !refStaff.Enabled || refQuotes.Enabled {
		t.Fatal("unallowed scope request must leave all rows unchanged")
	}

	// Unknown scope fails validation.
	f.client.ActingAs(&f.owner).PutJSON(base+"/scopes", map[string]any{
		"scopes": map[string]bool{"payments": true},
	}).AssertStatus(422)
}

func TestHandoverMessageSaveAndClear(t *testing.T) {
	f := aiSetup(t, true)
	urlPath := "/p/" + f.prop.Code + "/settings/ai-assistant/handover-message"

	f.client.ActingAs(&f.owner).From("/p/"+f.prop.Code+"/settings/ai-assistant").Put(urlPath, url.Values{"handover_message": {"  Our team will WhatsApp you soon.  "}}).
		AssertRedirectBack()
	setting, err := core.EnsurePropertySettings(f.client.Context(), f.prop.ID)
	if err != nil || setting.AIHandoverMessage == nil || *setting.AIHandoverMessage != "Our team will WhatsApp you soon." {
		t.Fatalf("unexpected handover message: %v (%v)", setting.AIHandoverMessage, err)
	}

	f.client.ActingAs(&f.owner).From("/p/"+f.prop.Code+"/settings/ai-assistant").Put(urlPath, url.Values{"handover_message": {""}}).AssertRedirectBack()
	setting, err = core.EnsurePropertySettings(f.client.Context(), f.prop.ID)
	if err != nil || setting.AIHandoverMessage != nil {
		t.Fatalf("expected nil handover message after blank clear, got %v (%v)", setting.AIHandoverMessage, err)
	}
	count, _ := model.Query[models.ActivityLog]().WhereEq("event", "ai-assistant.handover-message-saved").Count(f.client.Context())
	if count != 2 {
		t.Fatalf("expected 2 handover message log entries, got %d", count)
	}
}

func TestScopeIsOnRequiresFeatureRequiredFeatureParentBothLayersAndKey(t *testing.T) {
	f := aiSetup(t, true)
	ctx := f.client.Context()
	bookingRow := seedScope(t, f.client, f.prop, models.AIScopeBookingEngine, true, true)
	conciergeRow := seedScope(t, f.client, f.prop, models.AIScopeConcierge, true, true)
	seedScope(t, f.client, f.prop, models.AIScopeStayDetails, true, true)
	seedKey(t, f.client, f.prop, "sk-test-ison-1234", new(models.AIKeyWorking))

	assertOn := func(scope models.AIScope, want bool) {
		t.Helper()
		got, err := aiassistant.IsOn(ctx, &f.prop, scope)
		if err != nil || got != want {
			t.Fatalf("IsOn(%s) = %v (%v), want %v", scope, got, err, want)
		}
	}

	// BookingEngine requires features.BookingEngine.
	assertOn(models.AIScopeBookingEngine, false)
	if err := feature.For(&f.prop).Activate(ctx, features.BookingEngine); err != nil {
		t.Fatal(err)
	}
	assertOn(models.AIScopeBookingEngine, true)

	// Concierge has no extra feature flag in Roommah; StayDetails requires Concierge place on.
	assertOn(models.AIScopeConcierge, true)
	assertOn(models.AIScopeStayDetails, true)

	conciergeRow.Enabled = false
	_ = model.Save(ctx, &conciergeRow)
	assertOn(models.AIScopeStayDetails, false)

	conciergeRow.Enabled, conciergeRow.Allowed = true, false
	_ = model.Save(ctx, &conciergeRow)
	assertOn(models.AIScopeConcierge, false)

	// Feature off turns everything off.
	bookingRow.Allowed = true
	_ = model.Save(ctx, &bookingRow)
	_ = feature.For(&f.prop).Deactivate(ctx, features.AiAssistant)
	assertOn(models.AIScopeBookingEngine, false)

	// Removing key turns everything off.
	_ = feature.For(&f.prop).Activate(ctx, features.AiAssistant)
	_, _ = aiassistant.RemoveKey(ctx, &f.owner, &f.prop)
	assertOn(models.AIScopeBookingEngine, false)
}

func TestAdminAllowsAndStopsScopePreservingPropertySwitch(t *testing.T) {
	f := aiSetup(t, true)
	scopeURL := "/admin/properties/" + f.prop.Code + "/ai-scopes/staff"

	featuresURL := "/admin/properties/" + f.prop.Code + "/features"
	f.client.ActingAs(&f.admin).From(featuresURL).PutJSON(scopeURL, map[string]bool{"allowed": true}).AssertRedirectBack()
	row, err := model.Query[models.PropertyAIScope]().WhereEq("property_id", f.prop.ID).WhereEq("scope", models.AIScopeStaff).First(f.client.Context())
	if err != nil || !row.Allowed || row.Enabled {
		t.Fatalf("expected allowed=true, enabled=false, got %+v (%v)", row, err)
	}

	row.Enabled = true
	_ = model.Save(f.client.Context(), &row)
	f.client.ActingAs(&f.admin).From(featuresURL).PutJSON(scopeURL, map[string]bool{"allowed": false}).AssertRedirectBack()

	ref, _ := model.Find[models.PropertyAIScope](f.client.Context(), row.ID)
	if ref.Allowed || !ref.Enabled {
		t.Fatalf("expected allowed=false with enabled=true preserved, got %+v", ref)
	}
	f.client.AssertDatabaseHas("activity_logs", db.Values{"event": "ai-assistant.scope-allowed", "property_id": f.prop.ID})
	f.client.AssertDatabaseHas("activity_logs", db.Values{"event": "ai-assistant.scope-stopped", "property_id": f.prop.ID})

	// Non-admin gets 404.
	f.client.ActingAs(&f.owner).PutJSON(scopeURL, map[string]bool{"allowed": true}).AssertNotFound()

	// Refused when AI assistant feature is off.
	plainProp := f.client.Create(factories.Property)
	f.client.ActingAs(&f.admin).From("/admin/properties/"+plainProp.Code+"/features").PutJSON("/admin/properties/"+plainProp.Code+"/ai-scopes/staff", map[string]bool{"allowed": true}).AssertRedirectBack()
	f.client.AssertDatabaseMissing("property_ai_scopes", db.Values{"property_id": plainProp.ID})
}

func TestAdminFeaturesShowsKeyStatusNeverKey(t *testing.T) {
	f := aiSetup(t, true)
	featuresURL := "/admin/properties/" + f.prop.Code + "/features"

	f.client.ActingAs(&f.admin).Get(featuresURL).AssertOK().
		AssertInertia("Admin/PropertyFeatures").
		AssertProp("aiAssistant.keyStatus.value", "none").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("aiAssistant.scopes", len(models.AllAIScopes())) })

	seedKey(t, f.client, f.prop, "sk-test-admin-secret-9999", new(models.AIKeyWorking))
	f.client.ActingAs(&f.admin).Get(featuresURL).AssertOK().
		AssertProp("aiAssistant.keyStatus.value", "working").
		AssertDontSee("sk-test-admin-secret")
}

func TestExperimentalPlacesHiddenUntilPlatformSwitchOn(t *testing.T) {
	f := aiSetup(t, false)
	seedKey(t, f.client, f.prop, "sk-test-exp-1234", new(models.AIKeyWorking))
	seedScope(t, f.client, f.prop, models.AIScopeStaff, true, true)
	seedScope(t, f.client, f.prop, models.AIScopeHowTo, true, true)
	seedScope(t, f.client, f.prop, models.AIScopeBookingEngine, true, true)

	ctx := f.client.Context()
	if on, _ := aiassistant.IsOn(ctx, &f.prop, models.AIScopeStaff); on {
		t.Fatal("expected unreleased Staff scope to be off")
	}
	if scopes, _ := aiassistant.ForProperty(ctx, &f.prop); len(scopes) != 0 {
		t.Fatalf("expected no hotel scopes while unreleased, got %v", scopes)
	}

	// Only the 5 non-experimental scopes show on admin features (concierge, api, unit-quotes, stay-details, guest-requests).
	f.client.ActingAs(&f.admin).Get("/admin/properties/" + f.prop.Code + "/features").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("aiAssistant.scopes", 5) })

	// Admin cannot modify unreleased scope.
	f.client.ActingAs(&f.admin).From("/admin/properties/"+f.prop.Code+"/features").PutJSON("/admin/properties/"+f.prop.Code+"/ai-scopes/staff", map[string]bool{"allowed": false}).AssertRedirectBack()
	row, _ := model.Query[models.PropertyAIScope]().WhereEq("property_id", f.prop.ID).WhereEq("scope", models.AIScopeStaff).First(ctx)
	if !row.Allowed {
		t.Fatal("expected unreleased scope row to stay unchanged")
	}

	// Enabling platform switch via admin settings brings back Staff and HowTo.
	f.client.ActingAs(&f.admin).PutJSON("/admin/settings", map[string]any{
		"ai_staff_helper_enabled": true,
	}).AssertRedirect("/admin/settings")

	if on, _ := aiassistant.IsOn(ctx, &f.prop, models.AIScopeStaff); !on {
		t.Fatal("expected Staff scope on after platform switch enabled")
	}
	if on, _ := aiassistant.IsOn(ctx, &f.prop, models.AIScopeHowTo); !on {
		t.Fatal("expected HowTo scope on after platform switch enabled")
	}
	if rel, _ := aiassistant.IsReleased(ctx, models.AIScopeBookingEngine); rel {
		t.Fatal("expected BookingEngine to stay unreleased")
	}
}
