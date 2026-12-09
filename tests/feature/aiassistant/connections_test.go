package aiassistant_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions/aiassistant"
	"app/database/factories"
	"app/models"
)

func TestAdminCreatesAndRevokesAIConnections(t *testing.T) {
	f := aiSetup(t, true)
	seedScope(t, f.client, f.prop, models.AIScopeAPI, true, false)
	seedKey(t, f.client, f.prop, "sk-test-api-1234", new(models.AIKeyWorking))
	chatAPIURL := "/admin/properties/" + f.prop.Code + "/chat-api"

	f.client.ActingAs(&f.admin).Get(chatAPIURL).AssertOK().
		AssertInertia("Admin/PropertyChatApi").
		AssertProp("hasKey", true).
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("connections", 0) })

	f.client.ActingAs(&f.admin).Post(chatAPIURL+"/connections", url.Values{"name": {"n8n – WhatsApp"}}).
		AssertRedirect(chatAPIURL).
		AssertHeaderContains("Cache-Control", "no-store")

	conn, err := model.Query[models.AIConnection]().WhereEq("property_id", f.prop.ID).First(f.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if conn.Name != "n8n – WhatsApp" || !conn.IsActive() {
		t.Fatalf("expected active connection, got %+v", conn)
	}
	f.client.AssertDatabaseHas("activity_logs", db.Values{
		"event":        "api-access.token-created",
		"subject_type": "ai_connection",
		"subject_id":   conn.ID,
	})

	// Property settings status rail reflects active Chat API connection count.
	f.client.ActingAs(&f.owner).Get("/p/"+f.prop.Code+"/settings/ai-assistant/places").AssertOK().
		AssertProp("status.chatApiAllowed", true).
		AssertProp("status.chatApiConnections", 1)

	// Revoke connection clears digest and marks revoked_at.
	revokeURL := fmt.Sprintf("%s/connections/%d", chatAPIURL, conn.ID)
	f.client.ActingAs(&f.admin).From(chatAPIURL).Delete(revokeURL).AssertRedirectBack()

	revoked, _ := model.Find[models.AIConnection](f.client.Context(), conn.ID)
	if revoked.RevokedAt == nil || revoked.TokenDigest != nil || revoked.IsActive() {
		t.Fatalf("expected revoked connection with cleared token digest, got %+v", revoked)
	}
	f.client.AssertDatabaseHas("activity_logs", db.Values{
		"event":        "api-access.token-revoked",
		"subject_type": "ai_connection",
		"subject_id":   conn.ID,
	})

	// Second revoke is a safe no-op.
	f.client.ActingAs(&f.admin).From(chatAPIURL).Delete(revokeURL).AssertRedirectBack()
}

func TestAIConnectionTokenAuthenticatesUntilRevoked(t *testing.T) {
	f := aiSetup(t, true)
	ctx := f.client.Context()
	conn, plainToken, err := aiassistant.CreateConnection(ctx, &f.admin, &f.prop, "WhatsApp bridge")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(plainToken, "rm_ai_") {
		t.Fatalf("expected rm_ai_ prefix, got %q", plainToken)
	}
	if conn.TokenDigest == nil || strings.Contains(*conn.TokenDigest, plainToken) {
		t.Fatal("stored digest must be hashed, not plain token")
	}

	authed, err := aiassistant.AuthenticateConnection(ctx, plainToken)
	if err != nil || authed.ID != conn.ID {
		t.Fatalf("expected token to authenticate connection %d, got %+v (%v)", conn.ID, authed, err)
	}

	ok, err := aiassistant.RevokeConnection(ctx, &f.admin, &f.prop, conn.ID)
	if err != nil || !ok {
		t.Fatalf("expected revoke to succeed, got %v (%v)", ok, err)
	}
	if _, err := aiassistant.AuthenticateConnection(ctx, plainToken); err == nil {
		t.Fatal("expected revoked token to fail authentication")
	}
}

func TestAdminCannotManageConnectionsWhenSwitchOffOrCrossProperty(t *testing.T) {
	f := aiSetup(t, true)
	chatAPIURL := "/admin/properties/" + f.prop.Code + "/chat-api"

	// API scope not allowed -> 404.
	f.client.ActingAs(&f.admin).Get(chatAPIURL).AssertNotFound()
	f.client.ActingAs(&f.admin).Post(chatAPIURL+"/connections", url.Values{"name": {"n8n"}}).AssertNotFound()

	// Non-admin gets 404 even when allowed.
	seedScope(t, f.client, f.prop, models.AIScopeAPI, true, false)
	f.client.ActingAs(&f.owner).Get(chatAPIURL).AssertNotFound()

	// Cross-property revoke returns 404 and leaves other property's connection active.
	otherProp := f.client.Create(factories.Property)
	otherConn, _, err := aiassistant.CreateConnection(f.client.Context(), &f.admin, &otherProp, "Other n8n")
	if err != nil {
		t.Fatal(err)
	}
	f.client.ActingAs(&f.admin).Delete(fmt.Sprintf("%s/connections/%d", chatAPIURL, otherConn.ID)).AssertNotFound()

	ref, _ := model.Find[models.AIConnection](f.client.Context(), otherConn.ID)
	if ref.RevokedAt != nil {
		t.Fatal("other property connection must remain active")
	}
}
