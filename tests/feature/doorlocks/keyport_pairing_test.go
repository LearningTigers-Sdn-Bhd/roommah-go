package doorlocks_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/actions/doorlocks"
	"app/models"
)

func TestKeyportPairingCodeLifecycleAndTokenStorage(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()

	code, _, err := doorlocks.CreateKeyportPairingCode(ctx, &f.Prop, &f.Owner)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[A-Z2-9]{4}-[A-Z2-9]{4}$`).MatchString(code) {
		t.Fatalf("unexpected pairing code shape: %q", code)
	}
	sum := sha256.Sum256([]byte(code))
	codeRow, err := model.Query[models.KeyportPairingCode]().WhereEq("code_hash", hex.EncodeToString(sum[:])).First(ctx)
	if err != nil {
		t.Fatalf("pairing code hash not saved: %v", err)
	}
	if codeRow.UsedAt != nil {
		t.Fatal("fresh pairing code should be unused")
	}

	resp := keyportPost(f.Client, "/api/keyport/v1/pair", "", map[string]any{
		"pairing_code":  code,
		"device_name":   "Reception PC",
		"platform":      "windows-amd64",
		"agent_version": "0.2.0",
	}).AssertOK().
		AssertJSONPath("property_code", f.Prop.Code).
		AssertJSONPath("property_name", f.Prop.Name).
		AssertJSONPath("poll_seconds", 0)

	var out doorlocks.KeyportPairingResult
	if err := json.Unmarshal([]byte(resp.Body), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.DeviceToken, "rmh_live_") {
		t.Fatalf("expected rmh_live_ token, got %q", out.DeviceToken)
	}
	device, err := model.Query[models.KeyportDevice]().WhereEq("public_id", out.DeviceID).First(ctx)
	if err != nil || device.PropertyID != f.Prop.ID {
		t.Fatalf("expected paired device for property %d, got %+v (%v)", f.Prop.ID, device, err)
	}
	tok, err := model.Find[models.APIToken](ctx, device.APITokenID)
	if err != nil || tok.Ability != models.APIAbilityKeyport {
		t.Fatalf("expected keyport:agent API token, got %+v (%v)", tok, err)
	}
	tokSum := sha256.Sum256([]byte(out.DeviceToken))
	if tok.TokenDigest != hex.EncodeToString(tokSum[:]) {
		t.Fatal("API token digest mismatch")
	}

	// Single-use: second pair returns 409 pairing_code_used.
	assertStatus(t, keyportPost(f.Client, "/api/keyport/v1/pair", "", map[string]any{
		"pairing_code": code, "device_name": "Second PC",
	}), http.StatusConflict).AssertJSONPath("error.code", "pairing_code_used")
}

func TestKeyportPairingCanonicalVariantsExpiryVersionAndValidation(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()

	// Accepts lowercase, no dash, and spaced forms.
	for _, transform := range []func(string) string{
		strings.ToLower,
		func(s string) string { return strings.ReplaceAll(s, "-", "") },
		func(s string) string { return strings.ReplaceAll(s, "-", " ") },
		func(s string) string { return strings.ToLower(strings.ReplaceAll(s, "-", "")) },
	} {
		code, _, err := doorlocks.CreateKeyportPairingCode(ctx, &f.Prop, &f.Owner)
		if err != nil {
			t.Fatal(err)
		}
		keyportPost(f.Client, "/api/keyport/v1/pair", "", map[string]any{
			"pairing_code": transform(code), "device_name": "Desk PC",
		}).AssertOK()
	}

	// Expired code -> 410 pairing_code_expired.
	expCode, _, err := doorlocks.CreateKeyportPairingCode(ctx, &f.Prop, &f.Owner)
	if err != nil {
		t.Fatal(err)
	}
	f.Client.Travel(11 * time.Minute)
	assertStatus(t, keyportPost(f.Client, "/api/keyport/v1/pair", "", map[string]any{
		"pairing_code": expCode, "device_name": "Late PC",
	}), http.StatusGone).AssertJSONPath("error.code", "pairing_code_expired")

	// Unknown code -> 404 invalid_pairing_code.
	keyportPost(f.Client, "/api/keyport/v1/pair", "", map[string]any{
		"pairing_code": "AAAA-AAAA", "device_name": "Unknown PC",
	}).AssertNotFound().AssertJSONPath("error.code", "invalid_pairing_code")

	// Missing X-Keyport-Version -> 426 upgrade_required.
	assertStatus(t, f.Client.PostJSON("/api/keyport/v1/pair", map[string]any{
		"pairing_code": "AAAA-AAAA", "device_name": "Old PC",
	}), http.StatusUpgradeRequired).AssertJSONPath("error.code", "upgrade_required")

	// Missing required fields -> 422 invalid_request.
	assertStatus(t, keyportPost(f.Client, "/api/keyport/v1/pair", "", map[string]any{}), http.StatusUnprocessableEntity).
		AssertJSONPath("error.code", "invalid_request")
}

func TestKeyportUnpairRevokesDeviceAndAPIToken(t *testing.T) {
	f := setupKeyportFixture(t, true)
	ctx := f.Client.Context()

	keyportPost(f.Client, "/api/keyport/v1/unpair", f.Token, map[string]any{}).AssertNoContent()

	dev, err := model.Find[models.KeyportDevice](ctx, f.Device.ID)
	if err != nil || dev.RevokedAt == nil {
		t.Fatalf("expected device revoked_at set, got %+v (%v)", dev, err)
	}
	tok, err := model.Find[models.APIToken](ctx, dev.APITokenID)
	if err != nil || tok.RevokedAt == nil {
		t.Fatalf("expected api_token revoked_at set, got %+v (%v)", tok, err)
	}
	keyportPost(f.Client, "/api/keyport/v1/jobs/claim", f.Token, map[string]any{}).AssertUnauthorized()
}
