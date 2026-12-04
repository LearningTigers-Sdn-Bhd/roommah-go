package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func loadSeededSpike(t *testing.T, client *laraveltest.Client) (models.Property, models.UnitType, models.RatePlan) {
	t.Helper()
	client.Seed("spike")

	prop, err := model.Query[models.Property]().WhereEq("code", "RM1101").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	unitType, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	plan, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return prop, unitType, plan
}

func TestPhase0SpikeEndToEndJourney(t *testing.T) {
	client := tests.New(t)
	prop, unitType, plan := loadSeededSpike(t, client)
	host, err := model.Query[models.User]().WhereEq("email", "host@roommah.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	tests.TrustBrowser(t, client, host)

	client.Post("/login", url.Values{
		"email":    {"host@roommah.test"},
		"password": {"password"},
	}).AssertRedirect("/p/RM1101/stays")

	client.Post("/p/RM1101/stays", url.Values{
		"unit_type_id":   {fmt.Sprint(unitType.ID)},
		"rate_plan_id":   {fmt.Sprint(plan.ID)},
		"arrival_date":   {"2026-10-12"},
		"departure_date": {"2026-10-14"},
		"adults":         {"2"},
		"guest_name":     {"Nurul Izzah"},
		"guest_email":    {"nurul@example.com"},
	}).AssertRedirectContains("/p/RM1101/stays/")

	stay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	folioURL := fmt.Sprintf("/p/RM1101/stays/%d/folio", stay.ID)

	client.Get(folioURL).AssertOK().
		AssertInertia("Stays/Folio").
		AssertProp("folio.balance", nil).
		AssertProp("folio.projectedTotal", "648.00")

	nightURL := fmt.Sprintf("/p/RM1101/stays/%d/night-charges", stay.ID)
	client.Post(nightURL, url.Values{"date": {"2026-10-12"}}).AssertRedirect(folioURL)
	client.From(folioURL).Post("/p/RM1101/business-date", nil).AssertRedirect(folioURL)
	client.Post(nightURL, url.Values{"date": {"2026-10-13"}}).AssertRedirect(folioURL)

	client.Get(folioURL).AssertOK().
		AssertProp("folio.balance", "648.00").
		AssertProp("folio.projectedTotal", "648.00").
		AssertProp("folio.unpostedNights", 0)

	client.Post(fmt.Sprintf("/p/RM1101/stays/%d/payments", stay.ID), url.Values{
		"purpose":         {"settlement"},
		"amount":          {"648.00"},
		"idempotency_key": {"journey-settle-1"},
	}).AssertRedirect(folioURL)

	client.Post(fmt.Sprintf("/p/RM1101/stays/%d/folio-closures", stay.ID), nil).AssertRedirect(folioURL)

	client.Get(folioURL).AssertOK().
		AssertProp("folio.status.value", "closed").
		AssertProp("folio.balance", "0.00").
		AssertProp("folio.canReopen", true)

	client.AssertDatabaseHas("folios", db.Values{"stay_id": stay.ID, "status": "closed"})
	client.AssertDatabaseCount("folio_lines", 5)
	client.AssertDatabaseCount("payments", 1)
}
