package guestapp_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/actions/ledger"
	"app/tests"
)

func TestWalkInShowsStaffAReturningGuestWithoutLinkingProfiles(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	fx := walkInFixture(t, client, "0.00")
	known, err := ledger.CreateGuest(client.Context(), &fx.Prop, nil, ledger.GuestInput{Name: "Aisha R.", Email: new("AISHA@example.test")})
	if err != nil {
		t.Fatal(err)
	}
	path := "/stay/" + fx.Prop.Code + "/walk-in"
	form := walkInDetails(t, client, fmt.Sprintf("%s/details?unit_type_id=%d&nights=2&adults=2", path, fx.UnitType.ID), "200.00")
	client.WithoutRedirects().PostJSON(path, form).AssertStatus(302)
	stay, err := db.SelectOne[struct{ ID, GuestID int64 }](client.Context(), "select id, guest_id from stays where property_id = ?", fx.Prop.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stay.GuestID == known.ID {
		t.Fatal("an unverified email must not attach a stored profile")
	}
	page := fmt.Sprintf("/p/%s/stays/%d", fx.Prop.Code, stay.ID)
	guestURL := fmt.Sprintf("/p/%s/guests/%d", fx.Prop.Code, stay.GuestID)
	client.ActingAs(&fx.User).Get(page).AssertInertia("Stays/Show").AssertProp("returningGuestUrl", guestURL)

	if err := ledger.MergeGuests(client.Context(), &fx.Prop, &fx.User, stay.GuestID, known.ID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&fx.User).Get(page).AssertInertia("Stays/Show").AssertPropMissing("returningGuestUrl")
}
