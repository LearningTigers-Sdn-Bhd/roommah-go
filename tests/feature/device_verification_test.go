package feature_test

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const chromeMacUA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

var sixDigitsPattern = regexp.MustCompile(`^\d{6}$`)

func signInExpectingDeviceCode(t *testing.T, client *laraveltest.Client, emails *mailtest.Fake, user models.User) string {
	t.Helper()

	before := len(emails.Sent[actions.NewDeviceCodeMail]())
	client.WithHeader("User-Agent", chromeMacUA).WithIP("203.0.113.42").
		Post("/login", url.Values{
			"email":    {user.Email},
			"password": {"password"},
		}).AssertRedirect("/login/verify-device").AssertGuest()

	sent := emails.Sent[actions.NewDeviceCodeMail]()
	if len(sent) != before+1 {
		t.Fatalf("expected %d new-device emails sent, got %d", before+1, len(sent))
	}

	return sent[len(sent)-1].Mailable.Code
}

func TestNewDeviceGetsEmailOTPAndTrustsBrowserFor90Days(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	emails := mailtest.New(client)
	prop := client.Create(factories.Property)
	staff := client.Create(factories.User.State(factories.ForProperty(prop), func(_ *factory.Faker, u *models.User) {
		u.Email = "aina@pulauinn.my"
	}))

	code := signInExpectingDeviceCode(t, client, emails, staff)
	if !sixDigitsPattern.MatchString(code) {
		t.Fatalf("expected 6-digit OTP code, got %q", code)
	}

	// Code stored hashed, never plaintext; email includes browser, IP, and 15-minute expiry.
	otpRow, err := model.Query[models.EmailOTP]().WhereEq("user_id", staff.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if otpRow.CodeHash == code || strings.Contains(otpRow.CodeHash, code) {
		t.Fatalf("expected email OTP to be stored hashed")
	}

	sent := emails.Sent[actions.NewDeviceCodeMail]()
	body := sent[0].Email.Text
	for _, want := range []string{code, "Chrome on macOS", "203.0.113.42", "15 minutes"} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected email body to contain %q, got:\n%s", want, body)
		}
	}

	// Verify page shows masked email and resend countdown.
	client.Get("/login/verify-device").AssertOK().AssertInertia("Auth/VerifyDevice").
		AssertInertiaMatches(func(p *webtest.JSON) {
			p.Equals("email", "a***@pulauinn.my").Equals("resendInSeconds", 60).Etc()
		})

	// Right code signs in, removes OTP row, sets HttpOnly+Secure+Lax 90-day cookie, and trusts browser.
	resp := client.WithHeader("User-Agent", chromeMacUA).Post("/login/verify-device", url.Values{
		"code": {code},
	}).AssertRedirect("/p/" + prop.Code + "/stays")

	deviceCookie := resp.Cookie(actions.TrustedDeviceCookie)
	if deviceCookie == nil || !deviceCookie.HttpOnly || !deviceCookie.Secure || deviceCookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("expected HttpOnly, Secure, SameSite=Lax trusted-device cookie, got %+v", deviceCookie)
	}

	client.AssertDatabaseEmpty("email_otps")
	trusted, err := model.Query[models.UserTrustedDevice]().WhereEq("user_id", staff.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	wantExpiry := date.Now(client.Context()).Add(90 * 24 * time.Hour)
	if !trusted.ExpiresAt.Equal(wantExpiry) {
		t.Fatalf("expected 90-day expiry %v, got %v", wantExpiry, trusted.ExpiresAt)
	}
}

func TestTrustedBrowserSkipsEmailOTPSharedBrowserAndExpiredTrust(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	emails := mailtest.New(client)
	prop := client.Create(factories.Property)
	staff := client.Create(factories.User.State(factories.ForProperty(prop)))
	other := client.Create(factories.User.State(factories.ForProperty(prop)))

	token := tests.TrustBrowser(t, client, staff)
	_, err := db.Exec(client.Context(), "update user_trusted_devices set expires_at = ? where user_id = ?",
		date.Now(client.Context()).Add(24*time.Hour), staff.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Trusted browser skips email OTP and slides expiry forward to 90 days.
	client.Post("/login", url.Values{"email": {staff.Email}, "password": {"password"}}).
		AssertRedirect("/p/" + prop.Code + "/stays")
	emails.AssertNothingSent()

	trusted, err := model.Query[models.UserTrustedDevice]().WhereEq("user_id", staff.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !trusted.ExpiresAt.Equal(date.Now(client.Context()).Add(90 * 24 * time.Hour)) {
		t.Fatalf("expected trust expiry to slide forward 90 days, got %v", trusted.ExpiresAt)
	}

	// Shared browser: second user verifies on the same browser; both share token_hash.
	client.Post("/logout", nil)
	code := signInExpectingDeviceCode(t, client, emails, other)
	client.Post("/login/verify-device", url.Values{"code": {code}}).
		AssertRedirect("/p/" + prop.Code + "/stays")

	devices, err := model.Query[models.UserTrustedDevice]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 2 || devices[0].TokenHash != actions.HashDeviceToken(token) || devices[1].TokenHash != actions.HashDeviceToken(token) {
		t.Fatalf("expected 2 trusted rows sharing browser token hash")
	}

	// Expired trust requires a fresh code.
	client.Post("/logout", nil)
	_, err = db.Exec(client.Context(), "update user_trusted_devices set expires_at = ? where user_id = ?",
		date.Now(client.Context()).Add(-time.Minute), staff.ID)
	if err != nil {
		t.Fatal(err)
	}
	signInExpectingDeviceCode(t, client, emails, staff)
}

func TestTOTPUsersAdminsDisabledCheckAndWrongPasswordSkipEmailOTP(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	prop := client.Create(factories.Property)

	// Confirmed TOTP user gets TOTP challenge, never email OTP.
	totpUser := client.Create(factories.User.State(factories.ForProperty(prop)))
	enableAndConfirmTwoFactor(t, client, &totpUser)
	client.Post("/login", url.Values{"email": {totpUser.Email}, "password": {"password"}}).
		AssertRedirect("/two-factor-challenge")
	emails.AssertNothingSent()

	// Platform admin signs in directly without email OTP.
	admin := client.Create(factories.User.State(factories.Admin))
	client.Post("/login", url.Values{"email": {admin.Email}, "password": {"password"}}).
		AssertRedirect("/admin/settings")
	emails.AssertNothingSent()
	client.Post("/logout", nil)

	// Staff with email_device_check = false skips email OTP.
	tempStaff := client.Create(factories.User.State(factories.ForProperty(prop)))
	_, err := db.Exec(client.Context(), "update users set email_device_check = false where id = ?", tempStaff.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.Post("/login", url.Values{"email": {tempStaff.Email}, "password": {"password"}}).
		AssertRedirect("/p/" + prop.Code + "/stays")
	emails.AssertNothingSent()
	client.Post("/logout", nil)

	// Wrong password never sends an email OTP.
	staff := client.Create(factories.User.State(factories.ForProperty(prop)))
	client.From("/login").Post("/login", url.Values{"email": {staff.Email}, "password": {"wrong"}}).
		AssertInvalid("email")
	emails.AssertNothingSent()
	client.AssertDatabaseEmpty("email_otps")
}

func TestEmailOTPExpiryWrongCodeLimitSingleUseAndDeactivatedUser(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	emails := mailtest.New(client)
	prop := client.Create(factories.Property)

	// Expired code (after 15 minutes) is rejected.
	staffA := client.Create(factories.User.State(factories.ForProperty(prop)))
	expiredCode := signInExpectingDeviceCode(t, client, emails, staffA)
	client.Travel(16 * time.Minute)
	client.From("/login/verify-device").Post("/login/verify-device", url.Values{"code": {expiredCode}}).
		AssertInvalid("code").AssertGuest()

	// Five wrong tries exhaust the code so even the real code fails afterward.
	staffB := client.Create(factories.User.State(factories.ForProperty(prop)))
	realCode := signInExpectingDeviceCode(t, client, emails, staffB)
	wrongCode := "000000"
	if realCode == wrongCode {
		wrongCode = "111111"
	}
	for range 5 {
		client.From("/login/verify-device").Post("/login/verify-device", url.Values{"code": {wrongCode}}).
			AssertInvalid("code")
	}
	otpRow, err := model.Query[models.EmailOTP]().WhereEq("user_id", staffB.ID).First(client.Context())
	if err != nil || otpRow.Attempts != 5 {
		t.Fatalf("expected 5 attempts recorded, got %+v (err=%v)", otpRow, err)
	}
	client.From("/login/verify-device").Post("/login/verify-device", url.Values{"code": {realCode}}).
		AssertInvalid("code").AssertGuest()

	// Deactivated user cannot complete verification.
	staffC := client.Create(factories.User.State(factories.ForProperty(prop)))
	codeC := signInExpectingDeviceCode(t, client, emails, staffC)
	_, err = db.Exec(client.Context(), "update users set deactivated_at = ? where id = ?", date.Now(client.Context()), staffC.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.From("/login/verify-device").Post("/login/verify-device", url.Values{"code": {codeC}}).
		AssertInvalid("code").AssertGuest()
}

func TestEmailOTPResendCooldownSingleUseAndPendingSessionRequired(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	emails := mailtest.New(client)
	prop := client.Create(factories.Property)
	staff := client.Create(factories.User.State(factories.ForProperty(prop)))

	// Visiting routes without a pending sign-in redirects to login.
	client.Get("/login/verify-device").AssertRedirect("/login")
	client.Post("/login/verify-device", url.Values{"code": {"123456"}}).AssertRedirect("/login")
	client.Post("/login/verify-device/resend", nil).AssertRedirect("/login")
	emails.AssertNothingSent()

	// Resend within 60 seconds is blocked; after 61 seconds a new code replaces the old one.
	firstCode := signInExpectingDeviceCode(t, client, emails, staff)
	client.Post("/login/verify-device/resend", nil).AssertRedirect("/login/verify-device")
	emails.AssertSentTimes[actions.NewDeviceCodeMail](1)

	client.Travel(61 * time.Second)
	client.Post("/login/verify-device/resend", nil).AssertRedirect("/login/verify-device")
	emails.AssertSentTimes[actions.NewDeviceCodeMail](2)

	sent := emails.Sent[actions.NewDeviceCodeMail]()
	secondCode := sent[1].Mailable.Code

	// Old code fails; new code succeeds once.
	if firstCode != secondCode {
		client.From("/login/verify-device").Post("/login/verify-device", url.Values{"code": {firstCode}}).
			AssertInvalid("code").AssertGuest()
	}
	client.Post("/login/verify-device", url.Values{"code": {secondCode}}).
		AssertRedirect("/p/" + prop.Code + "/stays")

	// Code row is gone, so it cannot be reused even from a fresh untrusted browser.
	client.AssertDatabaseEmpty("email_otps")
}

func TestDeviceCodesAreCappedPerHour(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	emails := mailtest.New(client)
	prop := client.Create(factories.Property)
	staff := client.Create(factories.User.State(factories.ForProperty(prop)))

	signInExpectingDeviceCode(t, client, emails, staff)
	for range actions.NewDeviceCodesPerHour - 1 {
		client.Travel(61 * time.Second)
		client.Post("/login/verify-device/resend", nil).AssertRedirect("/login/verify-device")
	}
	emails.AssertSentTimes[actions.NewDeviceCodeMail](actions.NewDeviceCodesPerHour)

	// Each code resets the 5-try limit, so a sixth code within the hour is refused.
	client.Travel(61 * time.Second)
	client.Post("/login/verify-device/resend", nil).AssertTooManyRequests()
	emails.AssertSentTimes[actions.NewDeviceCodeMail](actions.NewDeviceCodesPerHour)
}
