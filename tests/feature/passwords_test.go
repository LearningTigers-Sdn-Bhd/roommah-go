package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestUserCanResetPasswordViaEmailedLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	prop := client.Create(factories.Property)
	user := client.Create(factories.User.State(factories.ForProperty(prop)))
	tests.TrustBrowser(t, client, user)

	client.Get("/forgot-password").AssertOK().AssertInertia("Auth/ForgotPassword")

	client.From("/forgot-password").Post("/forgot-password", url.Values{
		"email": {user.Email},
	}).AssertRedirect("/forgot-password")

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("expected 1 reset email queued, got %d", len(sent))
	}

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	client.Get(link.RequestURI()).AssertOK().AssertInertia("Auth/ResetPassword").AssertProp("valid", true)

	client.Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"new-strong-password"},
		"password_confirmation": {"new-strong-password"},
	}).AssertRedirect("/login")

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"new-strong-password"},
	}).AssertRedirect("/p/" + prop.Code + "/stays")
}

func TestAuthenticatedUserCanChangeOwnPassword(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	user := client.Create(factories.User.State(factories.ForProperty(prop)))
	tests.TrustBrowser(t, client, user)

	client.ActingAs(&user).Get("/account/password").AssertOK().AssertInertia("Account/Password")

	// Wrong current password is rejected.
	client.ActingAs(&user).From("/account/password").Put("/account/password", url.Values{
		"current_password":      {"wrong-pass"},
		"password":              {"another-strong-pass"},
		"password_confirmation": {"another-strong-pass"},
	}).AssertInvalid("current_password")

	// Valid current password updates password.
	client.ActingAs(&user).Put("/account/password", url.Values{
		"current_password":      {"password"},
		"password":              {"another-strong-pass"},
		"password_confirmation": {"another-strong-pass"},
	}).AssertRedirect("/account/password")

	client.Post("/logout", nil).AssertRedirect("/login")
	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"another-strong-pass"},
	}).AssertRedirect("/p/" + prop.Code + "/stays")
}
