package fixtures

import (
	"net/url"
	"testing"

	"github.com/pquerna/otp/totp"
	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/actions/access"
	"app/models"
)

const ChromeMacUA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

func SignInExpectingDeviceCode(t *testing.T, client *laraveltest.Client, emails *mailtest.Fake, user models.User) string {
	t.Helper()

	before := len(emails.Sent[access.NewDeviceCodeMail]())
	client.WithHeader("User-Agent", ChromeMacUA).WithIP("203.0.113.42").
		Post("/login", url.Values{
			"email":    {user.Email},
			"password": {"password"},
		}).AssertRedirect("/login/verify-device").AssertGuest()

	sent := emails.Sent[access.NewDeviceCodeMail]()
	if len(sent) != before+1 {
		t.Fatalf("expected %d new-device emails sent, got %d", before+1, len(sent))
	}

	return sent[len(sent)-1].Mailable.Code
}

func EnableAndConfirmTwoFactor(t *testing.T, client *laraveltest.Client, user *models.User) (string, []string) {
	t.Helper()

	setup, err := access.BeginTwoFactorSetup(client.Context(), user)
	if err != nil {
		t.Fatal(err)
	}

	code, err := totp.GenerateCode(setup.SetupKey, date.Now(client.Context()))
	if err != nil {
		t.Fatal(err)
	}

	codes, err := access.ConfirmTwoFactorSetup(client.Context(), user, code)
	if err != nil {
		t.Fatal(err)
	}

	return setup.SetupKey, codes
}
