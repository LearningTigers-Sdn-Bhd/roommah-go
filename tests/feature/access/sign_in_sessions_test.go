package access_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/access"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSignInSessionsListLogOutOthersAndSignOut(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	if _, err := db.Exec(ctx, "update users set email_device_check = false where id = ?", owner.ID); err != nil {
		t.Fatal(err)
	}
	client.Post("/login", url.Values{"email": {owner.Email}, "password": {"password"}}).AssertRedirect("/p/" + prop.Code + "/stays")
	current, err := model.Query[models.SignInEvent]().WhereEq("user_id", owner.ID).First(ctx)
	if err != nil || current.LastActiveAt == nil {
		t.Fatalf("sign-in row = %+v (%v), want one with a last active time", current, err)
	}
	other := models.SignInEvent{UserID: &owner.ID, Result: models.SignInSucceeded, Browser: "Safari", OS: "iOS",
		OccurredAt: date.Now(ctx), LastActiveAt: new(date.Now(ctx))}
	if err := model.Create(ctx, &other); err != nil {
		t.Fatal(err)
	}
	client.Get("/account/security").AssertOK().AssertInertia("Account/Security").
		AssertProp("sessions.0.browser", "Safari").AssertProp("sessions.1.current", true)

	client.From("/account/security").DeleteJSON("/account/other-sessions", map[string]string{"password": "wrong"}).AssertInvalid("password")
	client.AssertDatabaseHas("sign_in_events", db.Values{"id": other.ID, "signed_out_at": nil})
	client.DeleteJSON("/account/other-sessions", map[string]string{"password": "password"}).AssertRedirect("/account/security")
	client.AssertDatabaseMissing("sign_in_events", db.Values{"id": other.ID, "signed_out_at": nil})
	client.AssertDatabaseHas("sign_in_events", db.Values{"id": current.ID, "signed_out_at": nil})
	client.Get("/account/security").AssertOK()

	client.Post("/logout", nil).AssertRedirect("/login")
	client.AssertDatabaseMissing("sign_in_events", db.Values{"id": current.ID, "signed_out_at": nil})
}

func TestTrustedDevicesListForgetOwnAndBlockOtherUsers(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	other := client.Create(factories.User)
	now := date.Now(ctx)

	curToken := "abcdefghijklmnopqrstuvwxyz0123456789ABCD"
	otherToken := "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcd"
	expiredToken := "9999999999ABCDEFGHIJKLMNOPQRSTUVWXYZabcd"
	foreignToken := "8888888888ABCDEFGHIJKLMNOPQRSTUVWXYZabcd"

	curDev := models.UserTrustedDevice{
		UserID: owner.ID, TokenHash: access.HashDeviceToken(curToken), DeviceName: new("Chrome on macOS"),
		LastUsedAt: now, ExpiresAt: now.Add(30 * 24 * time.Hour),
	}
	secondDev := models.UserTrustedDevice{
		UserID: owner.ID, TokenHash: access.HashDeviceToken(otherToken), DeviceName: new("Safari on iOS"),
		LastUsedAt: now.Add(-time.Hour), ExpiresAt: now.Add(30 * 24 * time.Hour),
	}
	expiredDev := models.UserTrustedDevice{
		UserID: owner.ID, TokenHash: access.HashDeviceToken(expiredToken), DeviceName: new("Old browser"),
		LastUsedAt: now.Add(-100 * 24 * time.Hour), ExpiresAt: now.Add(-time.Hour),
	}
	foreignDev := models.UserTrustedDevice{
		UserID: other.ID, TokenHash: access.HashDeviceToken(foreignToken), DeviceName: new("Other user laptop"),
		LastUsedAt: now, ExpiresAt: now.Add(30 * 24 * time.Hour),
	}
	for _, dev := range []*models.UserTrustedDevice{&curDev, &secondDev, &expiredDev, &foreignDev} {
		if err := model.Create(ctx, dev); err != nil {
			t.Fatal(err)
		}
	}

	authed := client.ActingAs(&owner).WithCookie(access.TrustedDeviceCookie, curToken)
	authed.Get("/account/security").AssertOK().AssertInertia("Account/Security").
		AssertProp("trustedDevices.0.deviceName", "Chrome on macOS").
		AssertProp("trustedDevices.0.current", true).
		AssertProp("trustedDevices.1.deviceName", "Safari on iOS").
		AssertProp("trustedDevices.1.current", false)

	// Another user's trusted device returns 404 and is not deleted.
	authed.Delete(fmt.Sprintf("/account/trusted-devices/%d", foreignDev.ID)).AssertNotFound()
	client.AssertDatabaseHas("user_trusted_devices", db.Values{"id": foreignDev.ID})

	// Forgetting own device deletes it and redirects to security.
	authed.Delete(fmt.Sprintf("/account/trusted-devices/%d", secondDev.ID)).AssertRedirect("/account/security")
	client.AssertDatabaseMissing("user_trusted_devices", db.Values{"id": secondDev.ID})
	client.AssertDatabaseHas("user_trusted_devices", db.Values{"id": curDev.ID})

	// Forgetting the current device deletes it and expires the cookie.
	authed.Delete(fmt.Sprintf("/account/trusted-devices/%d", curDev.ID)).AssertRedirect("/account/security")
	client.AssertDatabaseMissing("user_trusted_devices", db.Values{"id": curDev.ID})
}
