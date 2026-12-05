package ledger_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestStaffCanViewStaysIndexAndBookingForm(t *testing.T) {
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)

	client.ActingAs(&fx.User).
		Get("/p/" + fx.Prop.Code + "/stays").
		AssertOK().
		AssertInertia("Stays/Index")

	client.ActingAs(&fx.User).
		Get("/p/" + fx.Prop.Code + "/stays/create").
		AssertOK().
		AssertInertia("Stays/Create")
}

func TestBookingFormCreatesStayWithQuotedNightsAndPreventsDoubleBooking(t *testing.T) {
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	postURL := "/p/" + fx.Prop.Code + "/stays"

	client.ActingAs(&fx.User).Post(postURL, url.Values{
		"unit_type_id":   {fmt.Sprint(fx.UnitType.ID)},
		"unit_id":        {fmt.Sprint(fx.UnitA.ID)},
		"rate_plan_id":   {fmt.Sprint(fx.Plan.ID)},
		"arrival_date":   {"2026-10-12"},
		"departure_date": {"2026-10-14"},
		"adults":         {"2"},
		"guest_name":     {"Farah Lim"},
		"guest_email":    {"farah@example.com"},
	}).AssertRedirectContains("/p/" + fx.Prop.Code + "/stays/")

	client.AssertDatabaseCount("stays", 1)
	client.AssertDatabaseCount("stay_nights", 2)
	client.AssertDatabaseHas("stay_nights", db.Values{
		"unit_id": fx.UnitA.ID,
		"amount":  "300.00",
	})

	// Booking the same unit on overlapping dates is refused.
	client.ActingAs(&fx.User).From(postURL+"/create").Post(postURL, url.Values{
		"unit_type_id":   {fmt.Sprint(fx.UnitType.ID)},
		"unit_id":        {fmt.Sprint(fx.UnitA.ID)},
		"rate_plan_id":   {fmt.Sprint(fx.Plan.ID)},
		"arrival_date":   {"2026-10-13"},
		"departure_date": {"2026-10-15"},
		"adults":         {"2"},
		"guest_name":     {"Hafiz Tan"},
	}).AssertInvalid("unit_id")

	// Auto-assign picks the second unit A-102 when A-101 is busy.
	client.ActingAs(&fx.User).Post(postURL, url.Values{
		"unit_type_id":   {fmt.Sprint(fx.UnitType.ID)},
		"rate_plan_id":   {fmt.Sprint(fx.Plan.ID)},
		"arrival_date":   {"2026-10-12"},
		"departure_date": {"2026-10-14"},
		"adults":         {"2"},
		"guest_name":     {"Hafiz Tan"},
	}).AssertRedirectContains("/p/" + fx.Prop.Code + "/stays/")

	stays, err := model.Query[models.Stay]().WhereEq("property_id", fx.Prop.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(stays) != 2 || stays[1].UnitID == nil || *stays[1].UnitID != fx.UnitB.ID {
		t.Fatalf("expected second stay on unit B (%d), got %+v", fx.UnitB.ID, stays)
	}

	// Third booking for the same dates has no free unit left.
	client.ActingAs(&fx.User).From(postURL+"/create").Post(postURL, url.Values{
		"unit_type_id":   {fmt.Sprint(fx.UnitType.ID)},
		"rate_plan_id":   {fmt.Sprint(fx.Plan.ID)},
		"arrival_date":   {"2026-10-12"},
		"departure_date": {"2026-10-14"},
		"adults":         {"2"},
		"guest_name":     {"Third Guest"},
	}).AssertInvalid("unit_type_id")
}

func TestBookingFormValidatesDatesAndOccupancy(t *testing.T) {
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	postURL := "/p/" + fx.Prop.Code + "/stays"

	client.ActingAs(&fx.User).From(postURL+"/create").Post(postURL, url.Values{
		"unit_type_id":   {fmt.Sprint(fx.UnitType.ID)},
		"rate_plan_id":   {fmt.Sprint(fx.Plan.ID)},
		"arrival_date":   {"2026-10-14"},
		"departure_date": {"2026-10-12"},
		"adults":         {"2"},
		"guest_name":     {"Invalid Dates"},
	}).AssertInvalid("departure_date")

	client.ActingAs(&fx.User).From(postURL+"/create").Post(postURL, url.Values{
		"unit_type_id":   {fmt.Sprint(fx.UnitType.ID)},
		"rate_plan_id":   {fmt.Sprint(fx.Plan.ID)},
		"arrival_date":   {"2026-10-12"},
		"departure_date": {"2026-10-14"},
		"adults":         {"5"},
		"guest_name":     {"Too Many Adults"},
	}).AssertInvalid("adults")
}
