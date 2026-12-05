package onboarding_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSelfSignupCreatesOneUnverifiedOwner(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	form := url.Values{
		"name": {"New Owner"}, "email": {"NEW@example.test"}, "property_name": {"Harbour Homes"},
		"password": {"secure-password"}, "password_confirmation": {"secure-password"},
	}
	client.Get("/register").AssertOK().AssertInertia("Auth/Register")
	client.Post("/register", form).AssertRedirect("/login").AssertGuest()
	form.Set("email", "new@example.test")
	client.Post("/register", form).AssertRedirect("/login").AssertGuest()
	client.AssertDatabaseCount("properties", 1)
	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseCount("property_memberships", 1)
	user, err := model.Query[models.User]().WhereEq("email", "new@example.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if user.EmailVerifiedAt != nil || !hash.Check("secure-password", user.Password) || user.PropertyID == nil {
		t.Fatal("registration did not create an unverified owner with a hashed password")
	}
	prop, err := model.Find[models.Property](client.Context(), *user.PropertyID)
	if err != nil || prop.OnboardingStartedAt == nil || prop.Status != models.PropertyOnboarding {
		t.Fatalf("expected an onboarding property, got %v", err)
	}

	queued := emails.Queued[auth.VerificationEmail]()
	if len(queued) != 1 || !queued[0].HasTo(user.Email) {
		t.Fatal("expected one verification email to the new owner")
	}
	signed, err := url.Parse(queued[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	settings := "/p/" + prop.Code + "/settings/property"
	client.ActingAs(&user).PutJSON(settings, map[string]any{}).AssertForbidden()
	client.ActingAs(&user).Get(settings).AssertRedirect("/email/verify")
	client.ActingAs(&user).Get("/email/verify").AssertInertia("Auth/VerifyEmail")
	other := client.Create(factories.User.State(factories.Admin).State(factories.Unverified))
	client.ActingAs(&other).Get(signed.RequestURI()).AssertRedirect("/email/verify")
	client.ActingAs(&user).Get(signed.RequestURI()).AssertRedirect(settings)

	verified, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil || verified.EmailVerifiedAt == nil {
		t.Fatal("expected the signed link to verify the right owner")
	}
	client.ActingAs(&verified).Get(settings).AssertOK()
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"secure-password"}}).
		AssertRedirect("/login/verify-device").AssertGuest()
}

func TestOwnerSignupIsThrottled(t *testing.T) {
	client := tests.New(t)
	for range 5 {
		client.From("/register").Post("/register", nil).AssertInvalid("email")
	}
	client.Post("/register", nil).AssertStatus(429)
}
