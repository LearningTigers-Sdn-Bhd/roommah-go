package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestLoginPageRendersForGuests(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestStaffCanLogInAndLogOut(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	user := client.Create(factories.User.State(factories.ForProperty(prop)))
	tests.TrustBrowser(t, client, user)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/p/" + prop.Code + "/stays")

	client.Post("/logout", nil).AssertRedirect("/login")
}

func TestLoginFailsWithWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"wrong-password"},
	}).AssertRedirect("/login").AssertInvalid("email")
}

func TestGuestIsRedirectedToLoginForPropertyRoutes(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)

	client.Get("/p/" + prop.Code).AssertRedirect("/login")
}

func TestCrossPropertyAccessReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	propA := client.Create(factories.Property)
	propB := client.Create(factories.Property)
	userA := client.Create(factories.User.State(factories.ForProperty(propA)))

	client.ActingAs(&userA).Get("/p/" + propA.Code).AssertRedirect("/p/" + propA.Code + "/stays")
	client.ActingAs(&userA).Get("/p/" + propB.Code).AssertNotFound()
	client.ActingAs(&userA).Get("/p/ZZ9999").AssertNotFound()
}
