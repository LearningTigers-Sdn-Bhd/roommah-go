package aiassistant_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions/access/apitokens"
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
		AssertProp("keyStatus.value", "working").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("connections", 0) })

	f.client.ActingAs(&f.admin).WithoutRedirects().Post(chatAPIURL+"/connections", url.Values{"name": {"n8n – WhatsApp"}}).
		AssertRedirect(chatAPIURL).
		AssertHeaderContains("Cache-Control", "no-store")

	conn, err := model.Query[models.AIConnection]().WhereEq("property_id", f.prop.ID).First(f.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	page := f.client.ActingAs(&f.admin).Get(chatAPIURL).
		AssertHeaderContains("Cache-Control", "no-store").
		AssertProp("connections.0.name", "n8n – WhatsApp").
		AssertProp("connections.0.status.value", "active")
	secret := page.Flash[string]("aiConnectionToken")
	token, err := apitokens.Authenticate(f.client.Context(), secret, f.prop.Code)
	if err != nil || token.ID != conn.APITokenID || token.Ability != models.APIAbilityAIChat {
		t.Fatal("the one-time secret must authenticate the connection's AI token", err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(secret)))
	f.client.AssertDatabaseHas("api_tokens", db.Values{"id": token.ID, "token_digest": digest})
	page = f.client.ActingAs(&f.admin).Get(chatAPIURL).AssertFlashMissing("aiConnectionToken")
	if strings.Contains(page.Body, secret) || strings.Contains(page.Body, digest) {
		t.Fatal("the secret or its digest reappeared after first view")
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

	revokeURL := fmt.Sprintf("%s/connections/%d", chatAPIURL, conn.ID)
	f.client.ActingAs(&f.admin).From(chatAPIURL).Delete(revokeURL).AssertRedirectBack()

	token, err = apitokens.Authenticate(f.client.Context(), secret, f.prop.Code)
	if err != nil && !db.IsNotFound(err) || token.ID != 0 {
		t.Fatal("the bearer credential must stop working after connection revocation", err)
	}
	f.client.ActingAs(&f.admin).Get(chatAPIURL).AssertProp("connections.0.status.value", "revoked")
	f.client.AssertDatabaseHas("activity_logs", db.Values{
		"event":        "api-access.token-revoked",
		"subject_type": "ai_connection",
		"subject_id":   conn.ID,
	})

	// Second revoke is a safe no-op.
	f.client.ActingAs(&f.admin).From(chatAPIURL).Delete(revokeURL).AssertRedirectBack()
}

func TestAIConnectionTokenIsRestrictedToItsPropertyAndAdminPage(t *testing.T) {
	f := aiSetup(t, true)
	ctx := f.client.Context()
	other := f.client.Create(factories.Property)
	conn, secret, err := aiassistant.CreateConnection(ctx, &f.admin, &f.prop, "WhatsApp bridge")
	if err != nil {
		t.Fatal(err)
	}
	if token, err := apitokens.Authenticate(ctx, secret, other.Code); err != nil && !db.IsNotFound(err) || token.ID != 0 {
		t.Fatal("the bearer credential must stay in its property", err)
	}
	if err := db.Transaction(ctx, func(ctx context.Context) error {
		return model.Create(ctx, &models.AIConnection{PropertyID: other.ID, APITokenID: conn.APITokenID})
	}); err == nil {
		t.Fatal("a connection cannot reference another property's token")
	}

	staffURL := "/p/" + f.prop.Code + "/settings/api-tokens"
	staff := f.client.ActingAs(&f.owner)
	staff.Get(staffURL).AssertPropMissing("tokens.0")
	staff.Delete(fmt.Sprintf("%s/%d", staffURL, conn.APITokenID)).AssertNotFound()
	f.client.AssertDatabaseHas("api_tokens", db.Values{"id": conn.APITokenID, "revoked_at": nil})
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

	f.client.AssertDatabaseHas("api_tokens", db.Values{"id": otherConn.APITokenID, "revoked_at": nil})
}
