package apiaccess_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestStaffIssueListAndRevokePropertyTokens(t *testing.T) {
	client := newAPIClient(t)
	client.TravelTo(time.Date(2026, 12, 9, 2, 0, 0, 0, time.UTC))
	property := client.Create(factories.Property)
	staff := client.Create(factories.OwnerOf(property))
	path := "/p/" + property.Code + "/settings/api-tokens"
	staffClient := client.ActingAs(&staff)
	staffClient.From(path).Post(path, url.Values{"name": {" "}, "ability": {"*"}}).AssertInvalid("name", "ability")
	staffClient.From(path).Post(path, url.Values{"name": {"Assistant"}, "ability": {"ai:chat"}}).AssertInvalid("ability")
	created := staffClient.WithoutRedirects().Post(path, url.Values{"name": {"Lobby kiosk"}, "ability": {"kiosk:*"}}).
		AssertRedirect(path).AssertHeader("Cache-Control", "no-store")
	var issued string
	created.AssertSessionWhere[string]("api-token.secret."+property.Code, func(encrypted string) bool {
		var err error
		issued, err = crypt.DecryptString(client.Context(), encrypted)
		return err == nil
	})
	page := staffClient.Get(path).AssertOK().AssertHeader("Cache-Control", "no-store").AssertInertia("Settings/ApiTokens").
		AssertProp("tokens.0.name", "Lobby kiosk").AssertProp("tokens.0.ability", "kiosk:*").AssertPropMissing("tokens.0.token_digest")
	token := revealedToken(t, page)
	if token != issued {
		t.Fatal("the revealed token differs from the encrypted session flash")
	}
	row, err := model.Query[models.APIToken]().WhereEq("property_id", property.ID).First(client.Context())
	if err != nil || row.TokenDigest != fmt.Sprintf("%x", sha256.Sum256([]byte(token))) {
		t.Fatal("the stored token must be its SHA-256 digest", err)
	}
	page = staffClient.Get(path).AssertFlashMissing("apiToken")
	if strings.Contains(page.Body, token) || strings.Contains(page.Body, row.TokenDigest) {
		t.Fatal("the token or digest reappeared in the settings response")
	}
	apiPath := "/api/token-probe/" + property.Code + "/kiosk"
	client.WithToken(token).GetJSON(apiPath).AssertOK().AssertJSONPath("property_id", property.ID)
	staffClient.Delete(path + "/" + fixtures.Itoa(row.ID)).AssertRedirect(path)
	staffClient.Delete(path + "/" + fixtures.Itoa(row.ID)).AssertRedirect(path)
	client.WithToken(token).GetJSON(apiPath).AssertUnauthorized()
	revoked, err := model.Find[models.APIToken](client.Context(), row.ID)
	if err != nil || revoked.RevokedAt == nil || !revoked.RevokedAt.Equal(date.Now(client.Context())) {
		t.Fatalf("expected revocation at the current time, got %v (%v)", revoked.RevokedAt, err)
	}
	staffClient.Get(path).AssertProp("tokens.0.revoked_at", revoked.RevokedAt)
	assertTokenAudit(t, client.Context(), property.ID, staff.ID, row.ID)
}

func revealedToken(t *testing.T, page *webtest.Response) string {
	t.Helper()
	token := page.Flash[string]("apiToken")
	if len(token) != 52 || !strings.HasPrefix(token, "rmh_live_") {
		t.Fatal("staff did not receive the newly issued token")
	}
	return token
}

func TestStaffTokenManagementEnforcesPermissionsAndProperty(t *testing.T) {
	client := tests.New(t)
	property := client.Create(factories.Property)
	other := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(property))
	cleaner := fixtures.CreateStaffWithRole(t, client, property, models.RoleCleaning)
	otherToken := client.Create(factories.APIToken.For("property", other))
	path := "/p/" + property.Code + "/settings/api-tokens"
	otherPath := "/p/" + other.Code + "/settings/api-tokens"
	client.ActingAs(&cleaner).Get(path).AssertForbidden()
	client.ActingAs(&cleaner).Post(path, url.Values{"name": {"Assistant"}, "ability": {"ai:chat"}}).AssertForbidden()
	client.ActingAs(&cleaner).Delete(path + "/" + fixtures.Itoa(otherToken.ID)).AssertForbidden()
	client.ActingAs(&owner).Get(otherPath).AssertNotFound()
	client.ActingAs(&owner).Get(path).AssertInertia("Settings/ApiTokens").AssertPropMissing("tokens.0")
	client.ActingAs(&owner).Delete(path + "/" + fixtures.Itoa(otherToken.ID)).AssertNotFound()
	client.AssertDatabaseHas("api_tokens", db.Values{"id": otherToken.ID, "revoked_at": nil})
}

func TestSupportSessionCannotManageAPITokens(t *testing.T) {
	client := tests.New(t)
	property := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(property))
	admin := client.Create(factories.User.State(factories.Admin))
	token := client.Create(factories.APIToken.For("property", property))
	client.Post("/login", url.Values{"email": {admin.Email}, "password": {"password"}}).AssertRedirect("/admin")
	client.Post("/admin/properties/"+property.Code+"/support-access", url.Values{
		"staff_id": {fixtures.Itoa(owner.ID)}, "reason": {"Review property settings"},
	}).AssertRedirect("/p/" + property.Code + "/stays")
	path := "/p/" + property.Code + "/settings/api-tokens"
	client.Get(path).AssertForbidden()
	client.Post(path, nil).AssertForbidden()
	client.Delete(path + "/" + fixtures.Itoa(token.ID)).AssertForbidden()
}

func TestAPITokenGuardChecksAbilityPropertyExpiryAndSession(t *testing.T) {
	client := newAPIClient(t)
	property := client.Create(factories.Property)
	other := client.Create(factories.Property)
	staff := client.Create(factories.OwnerOf(property))
	ai := issueToken(t, client.Context(), property.ID, models.APIAbilityAIChat)
	kiosk := issueToken(t, client.Context(), property.ID, models.APIAbilityKiosk)
	base := "/api/token-probe/" + property.Code
	client.ActingAs(&staff).GetJSON(base+"/ai").AssertUnauthorized().AssertHeader("WWW-Authenticate", "Bearer")
	client.WithToken("rmh_live_" + strings.Repeat("x", 43)).GetJSON(base + "/ai").AssertUnauthorized()
	client.WithToken(ai).GetJSON("/api/token-probe/" + other.Code + "/ai").AssertUnauthorized()
	client.WithToken(ai).GetJSON(base+"/kiosk").AssertUnauthorized().AssertJSONPath("error.code", "unauthorized")
	client.WithToken(kiosk).GetJSON(base + "/ai").AssertUnauthorized()
	client.WithToken(kiosk).GetJSON(base+"/kiosk").AssertOK().AssertJSONPath("has_staff", false)
	client.WithToken(ai).GetJSON(base+"/ai").AssertOK().AssertJSONPath("property_id", property.ID).AssertJSONPath("has_staff", false)
	client.WithToken(ai).GetJSON("/api/token-probe/current").AssertOK().AssertJSONPath("property_id", property.ID)
	execute(t, client.Context(), "update api_tokens set expires_at = ? where property_id = ? and ability = ?",
		date.Now(client.Context()).Add(time.Minute), property.ID, models.APIAbilityAIChat)
	client.Travel(time.Minute)
	client.WithToken(ai).GetJSON(base + "/ai").AssertUnauthorized()
	execute(t, client.Context(), "update properties set status = ? where id = ?", models.PropertySuspended, property.ID)
	client.WithToken(kiosk).GetJSON(base + "/kiosk").AssertUnauthorized()
}

func TestAPITokenGuardLimitsTokenAndRejectedIP(t *testing.T) {
	client := newAPIClient(t)
	client.Freeze() // keep all 240 requests inside one rate-limit window on a slow machine
	property := client.Create(factories.Property)
	first := issueToken(t, client.Context(), property.ID, models.APIAbilityAIChat)
	second := issueToken(t, client.Context(), property.ID, models.APIAbilityAIChat)
	api := "/api/token-probe/" + property.Code + "/ai"
	for range 120 {
		client.WithToken(first).GetJSON(api).AssertOK()
		client.GetJSON(api).AssertUnauthorized()
	}
	client.WithToken(first).WithIP("192.0.2.2").GetJSON(api).AssertTooManyRequests().AssertJSONPath("error.code", "rate_limited")
	client.GetJSON(api).AssertTooManyRequests().AssertJSONPath("error.code", "rate_limited")
	client.WithToken(second).GetJSON(api).AssertOK()
	client.WithIP("192.0.2.2").GetJSON(api).AssertUnauthorized()
}

func assertTokenAudit(t *testing.T, ctx context.Context, propertyID, staffID, tokenID int64) {
	t.Helper()
	for _, event := range []string{"api_token.created", "api_token.revoked"} {
		count, err := db.SelectOne[int](ctx, `select count(*) from activity_logs
			where property_id = ? and causer_id = ? and subject_id = ? and subject_type = 'api_token' and event = ?`,
			propertyID, staffID, tokenID, event)
		if err != nil || count != 1 {
			t.Fatalf("expected one %s audit entry, got %d (%v)", event, count, err)
		}
	}
}
