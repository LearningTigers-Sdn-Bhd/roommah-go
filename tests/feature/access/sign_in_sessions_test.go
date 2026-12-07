package access_test

import (
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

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
