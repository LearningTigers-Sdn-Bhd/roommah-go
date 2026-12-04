package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func createBookedStay(t *testing.T, fx spikeFixture, arrival, departure date.Date, client *laraveltest.Client) models.Stay {
	t.Helper()
	stay, err := actions.CreateStay(client.Context(), &fx.prop, &fx.user, actions.CreateStayInput{
		UnitTypeID:    fx.unitType.ID,
		UnitID:        new(fx.unitA.ID),
		RatePlanID:    fx.plan.ID,
		ArrivalDate:   arrival,
		DepartureDate: departure,
		Adults:        2,
		GuestName:     "Aisyah Wong",
	})
	if err != nil {
		t.Fatal(err)
	}
	return stay
}

func TestNightChargePostsChargeAndTaxIdempotently(t *testing.T) {
	client := tests.New(t)
	fx := createSpikeFixture(client)
	stay := createBookedStay(t, fx, date.Date{Year: 2026, Month: 10, Day: 12}, date.Date{Year: 2026, Month: 10, Day: 14}, client)
	nightURL := fmt.Sprintf("/p/%s/stays/%d/night-charges", fx.prop.Code, stay.ID)

	client.ActingAs(&fx.user).Post(nightURL, url.Values{"date": {"2026-10-12"}}).
		AssertRedirect(fmt.Sprintf("/p/%s/stays/%d/folio", fx.prop.Code, stay.ID))

	client.AssertDatabaseCount("folios", 1)
	client.AssertDatabaseCount("folio_lines", 2)

	folio, err := model.Query[models.Folio]().WhereEq("stay_id", stay.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	assertBalance(t, client.Context(), folio.ID, "324.00")

	// Re-posting the same night writes nothing.
	client.ActingAs(&fx.user).Post(nightURL, url.Values{"date": {"2026-10-12"}}).
		AssertRedirect(fmt.Sprintf("/p/%s/stays/%d/folio", fx.prop.Code, stay.ID))

	client.AssertDatabaseCount("folio_lines", 2)
	assertBalance(t, client.Context(), folio.ID, "324.00")
}

func TestNightAfterBusinessDateRefusedUntilDateAdvances(t *testing.T) {
	client := tests.New(t)
	fx := createSpikeFixture(client)
	stay := createBookedStay(t, fx, date.Date{Year: 2026, Month: 10, Day: 12}, date.Date{Year: 2026, Month: 10, Day: 14}, client)
	nightURL := fmt.Sprintf("/p/%s/stays/%d/night-charges", fx.prop.Code, stay.ID)

	client.ActingAs(&fx.user).From("/p/"+fx.prop.Code+"/stays").
		Post(nightURL, url.Values{"date": {"2026-10-13"}}).
		AssertInvalid("night_charge")
	client.AssertDatabaseCount("folio_lines", 0)

	// Advance business date to 2026-10-13 and post night 2.
	client.ActingAs(&fx.user).From("/p/"+fx.prop.Code+"/stays").
		Post("/p/"+fx.prop.Code+"/business-date", nil).
		AssertRedirect("/p/" + fx.prop.Code + "/stays")

	client.ActingAs(&fx.user).Post(nightURL, url.Values{"date": {"2026-10-13"}}).
		AssertRedirect(fmt.Sprintf("/p/%s/stays/%d/folio", fx.prop.Code, stay.ID))
	client.AssertDatabaseCount("folio_lines", 2)
	client.AssertDatabaseHas("folio_lines", db.Values{"posting_date": "2026-10-13", "service_date": "2026-10-13", "amount": "300.00"})
}

func TestReverseChargeReversesChargeAndTaxChildren(t *testing.T) {
	client := tests.New(t)
	fx := createSpikeFixture(client)
	stay := createBookedStay(t, fx, date.Date{Year: 2026, Month: 10, Day: 12}, date.Date{Year: 2026, Month: 10, Day: 13}, client)

	res, err := actions.PostNightCharge(client.Context(), &fx.prop, &fx.user, stay.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	chargeLine := res.Lines[0]
	taxLine := res.Lines[1]

	// Child tax line cannot be reversed alone.
	client.ActingAs(&fx.user).From("/p/"+fx.prop.Code+"/stays").
		Post(fmt.Sprintf("/p/%s/stays/%d/folio-lines/%d/reversals", fx.prop.Code, stay.ID, taxLine.ID), nil).
		AssertInvalid("line")

	// Reversing parent charge reverses both charge and tax.
	revURL := fmt.Sprintf("/p/%s/stays/%d/folio-lines/%d/reversals", fx.prop.Code, stay.ID, chargeLine.ID)
	client.ActingAs(&fx.user).Post(revURL, nil).
		AssertRedirect(fmt.Sprintf("/p/%s/stays/%d/folio", fx.prop.Code, stay.ID))

	assertBalance(t, client.Context(), res.Folio.ID, "0.00")
	client.AssertDatabaseCount("folio_lines", 4)

	// Reversing the same line twice is refused.
	client.ActingAs(&fx.user).From("/p/"+fx.prop.Code+"/stays").Post(revURL, nil).AssertInvalid("line")
}
