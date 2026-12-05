package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type spikeFixture struct {
	prop     models.Property
	user     models.User
	unitType models.UnitType
	unitA    models.Unit
	unitB    models.Unit
	plan     models.RatePlan
	tax      models.Tax
}

func createSpikeFixture(client *laraveltest.Client) spikeFixture {
	prop := client.Create(factories.Property)
	user := client.Create(factories.OwnerOf(prop))
	ut := client.Create(factories.UnitType.For("property", prop))
	unitA := client.Create(factories.Unit.For("property", prop).For("unit_type", ut), func(u *models.Unit) {
		u.Name = "A-101"
	})
	unitB := client.Create(factories.Unit.For("property", prop).For("unit_type", ut), func(u *models.Unit) {
		u.Name = "A-102"
	})
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut), func(p *models.RatePlan) {
		p.NightlyRate = numeric.MustParse("300.00")
	})
	tax := client.Create(factories.Tax.For("property", prop))

	return spikeFixture{prop: prop, user: user, unitType: ut, unitA: unitA, unitB: unitB, plan: plan, tax: tax}
}

func TestStaffCanViewStaysIndexAndBookingForm(t *testing.T) {
	client := tests.New(t)
	fx := createSpikeFixture(client)

	client.ActingAs(&fx.user).
		Get("/p/" + fx.prop.Code + "/stays").
		AssertOK().
		AssertInertia("Stays/Index")

	client.ActingAs(&fx.user).
		Get("/p/" + fx.prop.Code + "/stays/create").
		AssertOK().
		AssertInertia("Stays/Create")
}

func TestBookingFormCreatesStayWithQuotedNightsAndPreventsDoubleBooking(t *testing.T) {
	client := tests.New(t)
	fx := createSpikeFixture(client)
	postURL := "/p/" + fx.prop.Code + "/stays"

	client.ActingAs(&fx.user).Post(postURL, url.Values{
		"unit_type_id":   {fmt.Sprint(fx.unitType.ID)},
		"unit_id":        {fmt.Sprint(fx.unitA.ID)},
		"rate_plan_id":   {fmt.Sprint(fx.plan.ID)},
		"arrival_date":   {"2026-10-12"},
		"departure_date": {"2026-10-14"},
		"adults":         {"2"},
		"guest_name":     {"Farah Lim"},
		"guest_email":    {"farah@example.com"},
	}).AssertRedirectContains("/p/" + fx.prop.Code + "/stays/")

	client.AssertDatabaseCount("stays", 1)
	client.AssertDatabaseCount("stay_nights", 2)
	client.AssertDatabaseHas("stay_nights", db.Values{
		"unit_id": fx.unitA.ID,
		"amount":  "300.00",
	})

	// Booking the same unit on overlapping dates is refused.
	client.ActingAs(&fx.user).From(postURL+"/create").Post(postURL, url.Values{
		"unit_type_id":   {fmt.Sprint(fx.unitType.ID)},
		"unit_id":        {fmt.Sprint(fx.unitA.ID)},
		"rate_plan_id":   {fmt.Sprint(fx.plan.ID)},
		"arrival_date":   {"2026-10-13"},
		"departure_date": {"2026-10-15"},
		"adults":         {"2"},
		"guest_name":     {"Hafiz Tan"},
	}).AssertInvalid("unit_id")

	// Auto-assign picks the second unit A-102 when A-101 is busy.
	client.ActingAs(&fx.user).Post(postURL, url.Values{
		"unit_type_id":   {fmt.Sprint(fx.unitType.ID)},
		"rate_plan_id":   {fmt.Sprint(fx.plan.ID)},
		"arrival_date":   {"2026-10-12"},
		"departure_date": {"2026-10-14"},
		"adults":         {"2"},
		"guest_name":     {"Hafiz Tan"},
	}).AssertRedirectContains("/p/" + fx.prop.Code + "/stays/")

	stays, err := model.Query[models.Stay]().WhereEq("property_id", fx.prop.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(stays) != 2 || stays[1].UnitID == nil || *stays[1].UnitID != fx.unitB.ID {
		t.Fatalf("expected second stay on unit B (%d), got %+v", fx.unitB.ID, stays)
	}

	// Third booking for the same dates has no free unit left.
	client.ActingAs(&fx.user).From(postURL+"/create").Post(postURL, url.Values{
		"unit_type_id":   {fmt.Sprint(fx.unitType.ID)},
		"rate_plan_id":   {fmt.Sprint(fx.plan.ID)},
		"arrival_date":   {"2026-10-12"},
		"departure_date": {"2026-10-14"},
		"adults":         {"2"},
		"guest_name":     {"Third Guest"},
	}).AssertInvalid("unit_type_id")
}

func TestBookingFormValidatesDatesAndOccupancy(t *testing.T) {
	client := tests.New(t)
	fx := createSpikeFixture(client)
	postURL := "/p/" + fx.prop.Code + "/stays"

	client.ActingAs(&fx.user).From(postURL+"/create").Post(postURL, url.Values{
		"unit_type_id":   {fmt.Sprint(fx.unitType.ID)},
		"rate_plan_id":   {fmt.Sprint(fx.plan.ID)},
		"arrival_date":   {"2026-10-14"},
		"departure_date": {"2026-10-12"},
		"adults":         {"2"},
		"guest_name":     {"Invalid Dates"},
	}).AssertInvalid("departure_date")

	client.ActingAs(&fx.user).From(postURL+"/create").Post(postURL, url.Values{
		"unit_type_id":   {fmt.Sprint(fx.unitType.ID)},
		"rate_plan_id":   {fmt.Sprint(fx.plan.ID)},
		"arrival_date":   {"2026-10-12"},
		"departure_date": {"2026-10-14"},
		"adults":         {"5"},
		"guest_name":     {"Too Many Adults"},
	}).AssertInvalid("adults")
}
