package kiosk_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/feature"

	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestKioskFeatureFlagPermissionsCrossPropertyAndSupportBlock(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	other := fixtures.CreateStayFixture(client)
	cleaner := fixtures.CreateStaffWithRole(t, client, f.Prop, models.RoleCleaning)
	base := "/p/" + f.Prop.Code + "/settings/kiosks"

	// Flag off -> 404 on staff endpoints.
	client.ActingAs(&f.User).GetJSON(base).AssertNotFound()
	client.ActingAs(&f.User).PostJSON(base, map[string]string{"name": "Lobby"}).AssertNotFound()

	if err := feature.For(&f.Prop).Activate(client.Context(), features.Kiosks); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&cleaner).GetJSON(base).AssertForbidden()
	client.ActingAs(&other.User).GetJSON(base).AssertNotFound()

	// Support session has no access to kiosk settings.
	admin := client.Create(factories.User.State(factories.Admin))
	client.Post("/login", url.Values{"email": {admin.Email}, "password": {"password"}}).AssertRedirect("/admin")
	client.Post("/admin/properties/"+f.Prop.Code+"/support-access", url.Values{
		"staff_id": {fixtures.Itoa(f.User.ID)}, "reason": {"Review kiosk setup"},
	}).AssertRedirect("/p/" + f.Prop.Code + "/stays")
	client.GetJSON(base).AssertForbidden()
	client.PostJSON(base, map[string]string{"name": "Blocked"}).AssertForbidden()
}

func TestKioskPairingOneTimeUseAndConfig(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	if err := feature.For(&f.Prop).Activate(client.Context(), features.Kiosks); err != nil {
		t.Fatal(err)
	}
	base := "/p/" + f.Prop.Code + "/settings/kiosks"

	res := client.ActingAs(&f.User).PostJSON(base, map[string]string{"name": "Lobby Kiosk"}).
		AssertCreated().AssertHeader("Cache-Control", "no-store")
	created := decodeBody[struct {
		Kiosk struct {
			ID     int64  `json:"id"`
			Status string `json:"status"`
		} `json:"kiosk"`
		PairingCode string `json:"pairing_code"`
	}](t, res.Body)
	if len(created.PairingCode) != 9 || created.PairingCode[4] != '-' || created.Kiosk.Status != "waiting_for_pairing" {
		t.Fatalf("unexpected pairing creation: %+v", created)
	}
	client.AssertDatabaseMissing("kiosks", db.Values{"id": created.Kiosk.ID, "pairing_code_hash": created.PairingCode})

	pairRes := client.PostJSON("/api/kiosk/v1/pair", map[string]string{
		"pairing_code": strings.ToLower(created.PairingCode), "device_name": "Lobby-Tablet",
	}).AssertOK().AssertHeader("Cache-Control", "no-store")
	paired := decodeBody[struct {
		Token    string `json:"token"`
		Property struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"property"`
	}](t, pairRes.Body)
	if !strings.HasPrefix(paired.Token, "rmh_live_") || paired.Property.ID != f.Prop.ID {
		t.Fatalf("unexpected pair response: %+v", paired)
	}
	client.PostJSON("/api/kiosk/v1/pair", map[string]string{
		"pairing_code": created.PairingCode, "device_name": "Replay",
	}).AssertUnauthorized().AssertJSONPath("error.code", "kiosk_unauthorized")

	client.WithToken(paired.Token).GetJSON("/api/kiosk/v1/me").AssertOK().
		AssertHeader("Cache-Control", "no-store").
		AssertJSONPath("kiosk_name", "Lobby Kiosk").AssertJSONPath("property_name", f.Prop.Name)
	client.WithToken(paired.Token).GetJSON("/api/kiosk/v1/config").AssertOK().
		AssertJSONPath("key_mode", "pin").AssertJSONPath("walk_in_enabled", false).
		AssertJSONPath("idle_timeout_seconds", 60).AssertJSONPath("currency", f.Prop.Currency)
}

func TestKioskSettingsFlagToggleAndRevoke(t *testing.T) {
	e := setupKioskEnv(t)
	other := fixtures.CreateStayFixture(e.client)
	ctx := e.client.Context()
	if err := feature.For(&other.Prop).Activate(ctx, features.Kiosks); err != nil {
		t.Fatal(err)
	}
	base := "/p/" + e.f.Prop.Code + "/settings/kiosks"

	e.client.ActingAs(&e.f.User).PutJSON(base+"/settings", map[string]any{"walk_in_enabled": true, "idle_timeout_seconds": 10}).AssertInvalid("idle_timeout_seconds")
	e.client.ActingAs(&e.f.User).PutJSON(base+"/settings", map[string]any{"walk_in_enabled": true, "idle_timeout_seconds": 120}).AssertOK()
	e.client.WithToken(e.token).GetJSON("/api/kiosk/v1/config").AssertOK().
		AssertJSONPath("walk_in_enabled", true).AssertJSONPath("idle_timeout_seconds", 120)

	if err := feature.For(&e.f.Prop).Deactivate(ctx, features.Kiosks); err != nil {
		t.Fatal(err)
	}
	e.client.WithToken(e.token).GetJSON("/api/kiosk/v1/me").AssertUnauthorized().AssertJSONPath("error.code", "kiosk_unauthorized")
	if err := feature.For(&e.f.Prop).Activate(ctx, features.Kiosks); err != nil {
		t.Fatal(err)
	}
	e.client.WithToken(e.token).GetJSON("/api/kiosk/v1/me").AssertOK()

	e.client.ActingAs(&other.User).PostJSON("/p/"+other.Prop.Code+"/settings/kiosks/"+fixtures.Itoa(e.kiosk.ID)+"/revoke", nil).AssertNotFound()
	e.client.ActingAs(&e.f.User).PostJSON(base+"/"+fixtures.Itoa(e.kiosk.ID)+"/revoke", nil).AssertOK().
		AssertJSONPath("kiosk.status", "revoked")
	e.client.WithToken(e.token).GetJSON("/api/kiosk/v1/me").AssertUnauthorized().AssertJSONPath("error.code", "kiosk_unauthorized")
}

func TestKioskPairingCodeExpiresAfterTenMinutes(t *testing.T) {
	e := setupKioskEnv(t)
	base := "/p/" + e.f.Prop.Code + "/settings/kiosks"
	res := e.client.ActingAs(&e.f.User).PostJSON(base, map[string]string{"name": "Expiring"}).AssertCreated()
	created := decodeBody[struct {
		PairingCode string `json:"pairing_code"`
	}](t, res.Body)

	e.client.Travel(11 * time.Minute)
	e.client.PostJSON("/api/kiosk/v1/pair", map[string]string{
		"pairing_code": created.PairingCode, "device_name": "Late",
	}).AssertUnauthorized().AssertJSONPath("error.code", "kiosk_unauthorized")
}
