package reports_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestRoomsOnBooksCountsPaidNightsAndMovements(t *testing.T) {
	client, f := roomsOnBooksFixture(t)
	day := f.Prop.BusinessDate
	house := fixtures.CreateBookedStay(t, f, day.AddDays(-1), day.AddDays(1), client)
	client.PostJSON(roomBookStayURL(f, house.ID)+"/status", map[string]string{"status": "checked_in"}).AssertRedirect(roomBookStayURL(f, house.ID))
	guest := client.Create(factories.Guest.For("property", f.Prop))
	group := "/p/" + f.Prop.Code + "/stay-groups"
	client.PostJSON(group, map[string]any{"booker_id": guest.ID, "name": "Birding club", "billing_mode": "each_pays",
		"units": []map[string]any{{"unit_type_id": f.UnitType.ID, "rate_plan_id": f.Plan.ID, "unit_id": f.UnitB.ID,
			"arrival_date": day.String(), "departure_date": day.AddDays(2).String(), "adults": 1}}}).AssertRedirectContains(group + "/")
	free := createReportStay(t, client, f, reportUnit(client, f, "C-103"), day.AddDays(1), 1, models.StayComplimentary)
	cancel := createReportStay(t, client, f, reportUnit(client, f, "C-104"), day, 1, models.StayStandard)
	client.PostJSON(roomBookStayURL(f, cancel.ID)+"/status", map[string]string{"status": "cancelled"}).AssertRedirect(roomBookStayURL(f, cancel.ID))
	reportUnit(client, f, "C-105")
	client.AssertDatabaseHas("stays", db.Values{"id": free.ID, "free_stay_kind": models.StayComplimentary})

	url := fmt.Sprintf("/p/%s/reports/rooms-on-books?tab=on-the-books&from=%s&to=%s", f.Prop.Code, day, day.AddDays(1))
	page := client.Get(url).AssertInertia("Reports/Show")
	page.AssertProp("result.sections.0.rows.0", []string{day.String(), "1", "1", "0", "1", "2", "0", "5", "40.00", "100.00", "200.00"})
	page.AssertProp("result.sections.0.rows.1", []string{day.AddDays(1).String(), "2", "1", "1", "0", "2", "1", "5", "40.00", "100.00", "100.00"})
	page.AssertProp("result.sections.0.totals", []string{"Total", "", "2", "1", "1", "4", "1", "10", "40.00", "100.00", "300.00"})
}

func TestRoomsOnBooksShowsSignedBookingChanges(t *testing.T) {
	client, f := roomsOnBooksFixture(t)
	day := f.Prop.BusinessDate
	client.TravelTo(time.Date(2026, 10, 9, 3, 0, 0, 0, time.UTC))
	missed := createReportStay(t, client, f, f.UnitA, day, 1, models.StayStandard)
	cancelled := createReportStay(t, client, f, f.UnitA, day.AddDays(10), 2, models.StayStandard)
	moved := createReportStay(t, client, f, f.UnitB, day.AddDays(5), 3, models.StayStandard)
	client.TravelTo(time.Date(2026, 10, 10, 3, 0, 0, 0, time.UTC))
	created := createReportStay(t, client, f, f.UnitA, day.AddDays(2), 3, models.StayStandard)
	client.PostJSON(roomBookStayURL(f, cancelled.ID)+"/status", map[string]string{"status": "cancelled", "reason": "Flight cancelled"}).AssertRedirect(roomBookStayURL(f, cancelled.ID))
	client.PostJSON(roomBookStayURL(f, missed.ID)+"/status", map[string]string{"status": "no_show", "reason": "Did not arrive"}).AssertRedirect(roomBookStayURL(f, missed.ID))
	client.PutJSON(roomBookStayURL(f, moved.ID)+"/timeline", map[string]any{"unit_id": f.UnitB.ID,
		"arrival_date": moved.ArrivalDate.String(), "departure_date": moved.DepartureDate.AddDays(-1).String()}).AssertRedirect("/p/" + f.Prop.Code + "/calendar")

	url := "/p/" + f.Prop.Code + "/reports/rooms-on-books"
	page := client.Get(url + "?tab=changes").AssertInertia("Reports/Show")
	page.AssertProp("result.sections.0.rows.0.1", created.Reference).AssertProp("result.sections.0.rows.0.12", "300.00")
	page.AssertProp("result.sections.1.rows.0.11", "-2").AssertProp("result.sections.1.rows.0.12", "-200.00").
		AssertProp("result.sections.1.rows.0.15", "Flight cancelled")
	page.AssertProp("result.sections.2.rows.0.11", "-1").AssertProp("result.sections.2.rows.0.12", "-100.00")
	page.AssertProp("result.sections.3.rows.0.11", "-1").AssertProp("result.sections.3.rows.0.12", "-100.00").
		AssertProp("result.sections.3.rows.0.15", "Did not arrive")
	page.AssertProp("result.sections.4.rows.0.2", "-1").AssertProp("result.sections.4.rows.0.3", "-100.00")
	client.Get(url).AssertInertia("Reports/Show").AssertProp("result.sections.3.title", "Pick-up by length of stay")
	client.Get(url+"?tab=on-the-books").AssertInertia("Reports/Show").AssertProp("result.filters.to", day.AddDays(14).String())
}

func roomsOnBooksFixture(t *testing.T) (*laraveltest.Client, fixtures.StayFixture) {
	t.Helper()
	client := tests.New(t).TravelTo(time.Date(2026, 10, 10, 3, 0, 0, 0, time.UTC))
	f := fixtures.CreateStayFixture(client)
	f.Prop.BusinessDate = date.Date{Year: 2026, Month: 10, Day: 10}
	f.Plan.NightlyRate = numeric.MustParse("100.00")
	for _, save := range []error{model.Save(client.Context(), &f.Prop), model.Save(client.Context(), &f.Plan)} {
		if save != nil {
			t.Fatal(save)
		}
	}
	return client.ActingAs(&f.User), f
}

func createReportStay(t *testing.T, client *laraveltest.Client, f fixtures.StayFixture, unit models.Unit, arrival date.Date, nights int, kind models.FreeStayKind) models.Stay {
	t.Helper()
	stay, err := ledger.CreateStay(client.Context(), &f.Prop, &f.User, ledger.CreateStayInput{UnitID: &unit.ID, UnitTypeID: unit.UnitTypeID,
		RatePlanID: f.Plan.ID, GuestName: "Guest", ArrivalDate: arrival, DepartureDate: arrival.AddDays(nights), Adults: 1, FreeStayKind: kind})
	if err != nil {
		t.Fatal(err)
	}
	return stay
}

func reportUnit(client *laraveltest.Client, f fixtures.StayFixture, name string) models.Unit {
	return client.Create(factories.Unit.For("property", f.Prop).For("unit_type", f.UnitType), func(u *models.Unit) { u.Name = name })
}

func roomBookStayURL(f fixtures.StayFixture, id int64) string {
	return fmt.Sprintf("/p/%s/stays/%d", f.Prop.Code, id)
}
