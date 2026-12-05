package ledger_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
	"app/tests/fixtures"
)

func TestNotStartedFolioShowsScheduledNightsAndProjectedTotal(t *testing.T) {
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	stay := fixtures.CreateBookedStay(t, fx, date.Date{Year: 2026, Month: 10, Day: 12}, date.Date{Year: 2026, Month: 10, Day: 14}, client)

	client.ActingAs(&fx.User).
		Get(fmt.Sprintf("/p/%s/stays/%d/folio", fx.Prop.Code, stay.ID)).
		AssertOK().
		AssertInertia("Stays/Folio").
		AssertProp("folio.status.value", "not_started").
		AssertProp("folio.balance", nil).
		AssertProp("folio.projectedTotal", "648.00").
		AssertProp("folio.lineCount", 0).
		AssertProp("folio.unpostedNights", 2).
		AssertProp("folio.canPostNext", true).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("folio.rows", 4).
				Equals("folio.rows.0.state", "scheduled").
				Equals("folio.rows.0.amount", "300.00").
				Equals("folio.rows.0.tags.0.value", "scheduled").
				Equals("folio.rows.1.level", 1).
				Equals("folio.rows.1.amount", "24.00").
				Etc()
		})
}

func TestPostingNightMovesRowFromScheduledToPosted(t *testing.T) {
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	stay := fixtures.CreateBookedStay(t, fx, date.Date{Year: 2026, Month: 10, Day: 12}, date.Date{Year: 2026, Month: 10, Day: 14}, client)
	folioURL := fmt.Sprintf("/p/%s/stays/%d/folio", fx.Prop.Code, stay.ID)

	client.ActingAs(&fx.User).
		Post(fmt.Sprintf("/p/%s/stays/%d/night-charges", fx.Prop.Code, stay.ID), url.Values{"date": {"2026-10-12"}}).
		AssertRedirect(folioURL)

	client.ActingAs(&fx.User).
		Get(folioURL).
		AssertOK().
		AssertInertia("Stays/Folio").
		AssertProp("folio.status.value", "open").
		AssertProp("folio.balance", "324.00").
		AssertProp("folio.projectedTotal", "648.00").
		AssertProp("folio.lineCount", 2).
		AssertProp("folio.unpostedNights", 1).
		AssertProp("folio.canPostNext", false).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("folio.rows", 4).
				Equals("folio.rows.0.state", "posted").
				Equals("folio.rows.0.canReverse", true).
				Equals("folio.rows.2.state", "scheduled").
				Etc()
		})
}

func TestFolioRouteReturnsNotFoundAcrossProperties(t *testing.T) {
	client := tests.New(t)
	fxA := fixtures.CreateStayFixture(client)
	stayA := fixtures.CreateBookedStay(t, fxA, date.Date{Year: 2026, Month: 10, Day: 12}, date.Date{Year: 2026, Month: 10, Day: 13}, client)

	propB := client.Create(factories.Property)
	userB := client.Create(factories.OwnerOf(propB))

	client.ActingAs(&userB).Get(fmt.Sprintf("/p/%s/stays/%d/folio", fxA.Prop.Code, stayA.ID)).AssertNotFound()
	client.ActingAs(&userB).Get(fmt.Sprintf("/p/%s/stays/%d/folio", propB.Code, stayA.ID)).AssertNotFound()
}
