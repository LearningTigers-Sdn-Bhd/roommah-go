package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func enableAndConfirmTwoFactor(t *testing.T, client *laraveltest.Client, user *models.User) (string, []string) {
	t.Helper()

	setup, err := actions.BeginTwoFactorSetup(client.Context(), user)
	if err != nil {
		t.Fatal(err)
	}

	code, err := totp.GenerateCode(setup.SetupKey, date.Now(client.Context()))
	if err != nil {
		t.Fatal(err)
	}

	codes, err := actions.ConfirmTwoFactorSetup(client.Context(), user, code)
	if err != nil {
		t.Fatal(err)
	}

	return setup.SetupKey, codes
}

func TestTwoFactorEnableRequiresPasswordAndStaysInactiveUntilConfirmed(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	user := client.Create(factories.User.State(factories.ForProperty(prop)))
	tests.TrustBrowser(t, client, user)

	// Wrong password cannot start 2FA setup.
	client.ActingAs(&user).From("/account/security").Post("/account/two-factor", url.Values{
		"password": {"wrong-password"},
	}).AssertInvalid("password")

	// Valid password starts pending setup and encrypts secret at rest.
	client.ActingAs(&user).Post("/account/two-factor", url.Values{
		"password": {"password"},
	}).AssertRedirect("/account/security")

	fresh, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.TwoFactorSecret == nil || fresh.TwoFactorConfirmedAt != nil {
		t.Fatalf("expected pending encrypted secret with nil confirmed_at")
	}
	secret, err := crypt.DecryptString(client.Context(), *fresh.TwoFactorSecret)
	if err != nil {
		t.Fatal(err)
	}
	if *fresh.TwoFactorSecret == secret {
		t.Fatalf("expected two_factor_secret to be encrypted at rest")
	}

	// Security page shows QR data URL and setup key while pending.
	client.ActingAs(&fresh).Get("/account/security").AssertOK().AssertInertia("Account/Security").
		AssertInertiaMatches(func(p *webtest.JSON) {
			p.Equals("twoFactorEnabled", false).
				Equals("twoFactorPending", true).
				Equals("setupKey", secret).
				Etc()
		})

	// Unconfirmed 2FA must NOT trigger the challenge on login.
	client.Post("/logout", nil).AssertRedirect("/login")
	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/p/" + prop.Code + "/stays")
}

func TestTwoFactorConfirmActivatesAndShowsRecoveryCodesOnce(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	user := client.Create(factories.User.State(factories.ForProperty(prop)))
	tests.TrustBrowser(t, client, user)

	setup, err := actions.BeginTwoFactorSetup(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/p/" + prop.Code + "/stays")

	// Wrong code cannot confirm 2FA.
	client.From("/account/security").Post("/account/two-factor/confirm", url.Values{
		"code": {"000000"},
	}).AssertInvalid("code")

	// Valid TOTP code confirms 2FA and flashes 8 recovery codes once (stored hashed).
	code, err := totp.GenerateCode(setup.SetupKey, date.Now(client.Context()))
	if err != nil {
		t.Fatal(err)
	}
	client.Post("/account/two-factor/confirm", url.Values{"code": {code}}).
		AssertRedirect("/account/security").
		AssertInertiaMatches(func(p *webtest.JSON) {
			p.Equals("twoFactorEnabled", true).Count("recoveryCodes", 8).Etc()
		})

	confirmed, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !confirmed.HasConfirmedTwoFactor() || confirmed.TwoFactorRecoveryCodes == nil {
		t.Fatalf("expected confirmed two-factor with hashed recovery codes")
	}

	// Next page load does not re-show plaintext recovery codes.
	client.Get("/account/security").AssertOK().AssertInertiaMatches(func(p *webtest.JSON) {
		p.Equals("twoFactorEnabled", true).Count("recoveryCodes", 0).Etc()
	})
}

func TestTwoFactorLoginChallengeSkewWrongCodeAndReplayProtection(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	prop := client.Create(factories.Property)
	user := client.Create(factories.User.State(factories.ForProperty(prop)))

	// Guest without pending challenge is sent back to login.
	client.Get("/two-factor-challenge").AssertRedirect("/login")

	secret, _ := enableAndConfirmTwoFactor(t, client, &user)

	// Advance past confirmation step so fresh codes are accepted.
	client.Travel(60 * time.Second)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/two-factor-challenge").AssertGuest()

	client.Get("/two-factor-challenge").AssertOK().AssertInertia("Auth/TwoFactorChallenge")

	// Wrong code rejected.
	client.From("/two-factor-challenge").Post("/two-factor-challenge", url.Values{
		"code": {"000000"},
	}).AssertInvalid("code").AssertGuest()

	// Code from -1 step (30s ago) succeeds via +-1 step skew.
	prevStepCode, err := totp.GenerateCode(secret, date.Now(client.Context()).Add(-30*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	client.Post("/two-factor-challenge", url.Values{
		"code": {prevStepCode},
	}).AssertRedirect("/p/" + prop.Code + "/stays")

	// Replaying the exact same step code on a fresh login is rejected.
	client.Post("/logout", nil).AssertRedirect("/login")
	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/two-factor-challenge")

	client.From("/two-factor-challenge").Post("/two-factor-challenge", url.Values{
		"code": {prevStepCode},
	}).AssertInvalid("code").AssertGuest()

	// Next step succeeds.
	nextCode, err := totp.GenerateCode(secret, date.Now(client.Context()))
	if err != nil {
		t.Fatal(err)
	}
	client.Post("/two-factor-challenge", url.Values{
		"code": {nextCode},
	}).AssertRedirect("/p/" + prop.Code + "/stays")
}

func TestTwoFactorRecoveryCodeWorksOnceAndRegenerates(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	user := client.Create(factories.User.State(factories.ForProperty(prop)))

	_, recoveryCodes := enableAndConfirmTwoFactor(t, client, &user)
	if len(recoveryCodes) != 8 {
		t.Fatalf("expected 8 recovery codes, got %d", len(recoveryCodes))
	}

	// Plain recovery code must not appear in database column.
	fresh, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(*fresh.TwoFactorRecoveryCodes, recoveryCodes[0]) {
		t.Fatalf("recovery code stored in plaintext")
	}

	// First use of recovery code signs in.
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/two-factor-challenge")
	client.Post("/two-factor-challenge", url.Values{"recovery_code": {recoveryCodes[0]}}).
		AssertRedirect("/p/" + prop.Code + "/stays")

	// Second use of the same recovery code is rejected.
	client.Post("/logout", nil).AssertRedirect("/login")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/two-factor-challenge")
	client.From("/two-factor-challenge").Post("/two-factor-challenge", url.Values{
		"recovery_code": {recoveryCodes[0]},
	}).AssertInvalid("recovery_code").AssertGuest()

	// Regenerating requires valid password and invalidates old unused codes.
	client.ActingAs(&fresh).From("/account/security").Post("/account/two-factor/recovery-codes", url.Values{
		"password": {"wrong"},
	}).AssertInvalid("password")
	client.ActingAs(&fresh).Post("/account/two-factor/recovery-codes", url.Values{
		"password": {"password"},
	}).AssertRedirect("/account/security")

	client.Post("/logout", nil)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/two-factor-challenge")
	client.From("/two-factor-challenge").Post("/two-factor-challenge", url.Values{
		"recovery_code": {recoveryCodes[1]},
	}).AssertInvalid("recovery_code").AssertGuest()
}

func TestTwoFactorChallengeRateLimitAndDisableRequiresPassword(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	user := client.Create(factories.User.State(factories.ForProperty(prop)))
	tests.TrustBrowser(t, client, user)

	enableAndConfirmTwoFactor(t, client, &user)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/two-factor-challenge")

	// 5 wrong attempts hit validation; 6th attempt within a minute is rate-limited (429).
	for range 5 {
		client.From("/two-factor-challenge").Post("/two-factor-challenge", url.Values{
			"code": {"000000"},
		}).AssertInvalid("code")
	}
	client.Post("/two-factor-challenge", url.Values{"code": {"000000"}}).AssertStatus(429)

	// Disabling 2FA requires password confirmation.
	client.ActingAs(&user).From("/account/security").Delete("/account/two-factor").AssertInvalid("password")
	client.ActingAs(&user).From("/account/security").DeleteJSON("/account/two-factor", map[string]string{
		"password": "wrong-password",
	}).AssertInvalid("password")

	client.ActingAs(&user).DeleteJSON("/account/two-factor", map[string]string{
		"password": "password",
	}).AssertRedirect("/account/security")

	disabled, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if disabled.HasConfirmedTwoFactor() || disabled.TwoFactorSecret != nil {
		t.Fatalf("expected 2FA to be cleared after disable")
	}

	// Login now skips 2FA challenge.
	client.Post("/logout", nil)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/p/" + prop.Code + "/stays")
}

func TestSupportRequireTwoFactorBlocksAdminWritesWithoutConfirmed2FA(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SUPPORT_REQUIRE_2FA": "true"}))
	admin := client.Create(factories.User.State(factories.Admin))

	// Viewing admin settings stays open and surfaces supportTwoFactor.required = true.
	client.ActingAs(&admin).Get("/admin/settings").AssertOK().
		AssertInertiaMatches(func(p *webtest.JSON) {
			p.Equals("supportTwoFactor.required", true).Etc()
		})

	// Admin write blocked with redirect + error toast on web, 403 on JSON.
	client.ActingAs(&admin).From("/admin/settings").Put("/admin/settings", url.Values{
		"require_go_live_approval": {"true"},
		"media_disk":               {"local"},
	}).AssertRedirect("/admin/settings")
	client.ActingAs(&admin).PutJSON("/admin/settings", map[string]any{
		"require_go_live_approval": true,
		"media_disk":               "local",
	}).AssertStatus(403)

	// Once admin confirms 2FA, admin writes succeed and supportTwoFactor becomes null.
	enableAndConfirmTwoFactor(t, client, &admin)
	client.ActingAs(&admin).Get("/admin/settings").AssertOK().
		AssertInertiaMatches(func(p *webtest.JSON) {
			p.Equals("supportTwoFactor", nil).Etc()
		})
	client.ActingAs(&admin).Put("/admin/settings", url.Values{
		"require_go_live_approval":   {"true"},
		"media_disk":                 {"local"},
		"ai_booking_website_enabled": {"false"},
		"ai_staff_helper_enabled":    {"false"},
	}).AssertRedirect("/admin/settings")
}
