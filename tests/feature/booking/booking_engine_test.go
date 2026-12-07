package booking_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/booking"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

type directBookingFixture struct {
	prop  models.Property
	owner models.User
	kind  models.UnitType
	unit  models.Unit
	plan  models.RatePlan
	base  string
	staff string
}

func newDirectBooking(t *testing.T, client *laraveltest.Client) directBookingFixture {
	t.Helper()
	client.TravelTo(time.Date(2026, 10, 12, 2, 0, 0, 0, time.UTC))
	prop := fixtures.SetupProperty(client, models.PropertyLive)
	owner := client.Create(factories.OwnerOf(prop))
	ctx := client.Context()
	if err := ledger.SeedPropertyDefaults(ctx, &prop); err != nil {
		t.Fatal(err)
	}
	kind := client.Create(factories.UnitType.For("property", prop))
	unit := client.Create(factories.Unit.For("property", prop).For("unit_type", kind))
	plan, err := inventory.CreateRatePlan(ctx, &prop, &owner, inventory.RatePlanInput{
		Name: "Public rate", NightlyRate: numeric.MustParse("100.00"), UnitTypeIDs: []int64{kind.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update rate_plans set bookable_online = true where property_id = ? and id = ?", prop.ID, plan.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update taxes set enabled = false where property_id = ?", prop.ID); err != nil {
		t.Fatal(err)
	}
	return directBookingFixture{prop: prop, owner: owner, kind: kind, unit: unit, plan: plan,
		base: "/api/booking/" + prop.Code, staff: "/p/" + prop.Code + "/settings/booking-website"}
}

func (fx directBookingFixture) publish(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	if err := feature.For(&fx.prop).Activate(client.Context(), features.BookingEngine); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&fx.owner).From(fx.staff).PutJSON(fx.staff+"/publication", map[string]bool{
		"published": true, "confirm_test": true,
	}).AssertRedirect(fx.staff)
}

func (fx directBookingFixture) quoteInput() map[string]any {
	return map[string]any{
		"arrival": "2026-10-20", "departure": "2026-10-22", "adults": 2, "children": 0,
		"unit_type_id": fx.kind.ID, "rate_plan_id": fx.plan.ID,
	}
}

func (fx directBookingFixture) quote(t *testing.T, client *laraveltest.Client) booking.BookingQuote {
	t.Helper()
	var quote booking.BookingQuote
	response := client.PostJSON(fx.base+"/quote", fx.quoteInput()).AssertOK()
	if err := json.Unmarshal([]byte(response.Body), &quote); err != nil {
		t.Fatal(err)
	}
	return quote
}

func (fx directBookingFixture) holdInput(quote booking.BookingQuote) map[string]any {
	input := fx.quoteInput()
	input["quote_version"] = quote.Digest
	input["guest"] = map[string]string{
		"name": "Aisyah Rahman", "email": "aisyah@example.test", "phone": "+60123456789", "nationality": "MY",
	}
	return input
}

func TestBookingWebsitePermissionsAndGate(t *testing.T) {
	client := tests.New(t)
	fx := newDirectBooking(t, client)
	client.Get("/book/" + fx.prop.Code).AssertNotFound()
	client.PostJSON(fx.base+"/quote", fx.quoteInput()).AssertNotFound().AssertSee("not taking online bookings")
	ops := fixtures.CreateStaffWithRole(t, client, fx.prop, models.RoleOperations)
	other := newDirectBooking(t, client)
	staff := client.ActingAs(&ops)
	staff.Get(fx.staff).AssertForbidden()
	staff.PutJSON(fx.staff, nil).AssertForbidden()
	staff.PutJSON(fx.staff+"/publication", nil).AssertForbidden()
	staff.PutJSON(fx.staff+"/payment-mode", nil).AssertForbidden()
	staff.PutJSON(fx.staff+"/rate-plans/"+fixtures.Itoa(fx.plan.ID), nil).AssertForbidden()
	staff.PutJSON(fx.staff+"/content/1", nil).AssertForbidden()
	staff.PostJSON(fx.staff+"/content", nil).AssertForbidden()
	staff.PostJSON(fx.staff+"/hero", nil).AssertForbidden()
	staff.Get(fx.staff + "/client").AssertForbidden()
	staff.PostJSON(fx.staff+"/client", nil).AssertForbidden()
	staff.Delete(fx.staff + "/client").AssertForbidden()
	owner := client.ActingAs(&fx.owner)
	owner.Get(other.staff).AssertNotFound()
	owner.PutJSON(fx.staff+"/rate-plans/"+fixtures.Itoa(other.plan.ID), map[string]bool{"bookable_online": true}).AssertNotFound()
	foreignContent := models.BookingContent{PropertyID: other.prop.ID, Name: "Swimming pool", Kind: models.BookingAmenity}
	if err := model.Create(client.Context(), &foreignContent); err != nil {
		t.Fatal(err)
	}
	owner.PutJSON(fx.staff+"/content/"+fixtures.Itoa(foreignContent.ID), map[string]any{
		"name": "Pool", "kind": "amenity", "active": true,
	}).AssertNotFound()
	fx.publish(t, client)
	client.Get("/book/" + fx.prop.Code).AssertOK().AssertInertia("Booking/Site")
}

func TestBookingQuotesSplitTaxesAndRejectStaleAcceptance(t *testing.T) {
	client := tests.New(t)
	fx := newDirectBooking(t, client)
	fx.publish(t, client)
	ctx := client.Context()
	_, err := db.Exec(ctx, "update rate_plans set nightly_rate = 200 where property_id = ? and id = ?", fx.prop.ID, fx.plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, tax := range []models.Tax{
		{PropertyID: fx.prop.ID, Name: "Service tax", Code: "SST8", RateType: models.TaxRatePercent, Rate: numeric.MustParse("8"), Enabled: true},
		{PropertyID: fx.prop.ID, Name: "Tourism tax", Code: "TTX20", RateType: models.TaxRateFlat, Rate: numeric.MustParse("20"), Enabled: true, CollectAtCheckIn: true, ForeignGuestsOnly: true},
	} {
		if err := model.Create(ctx, &tax); err != nil {
			t.Fatal(err)
		}
		fixtures.LinkTax(t, client, fx.prop.ID, tax.ID, "unit_revenue")
	}
	input := fx.quoteInput()
	input["nationality"] = "SG"
	client.PostJSON(fx.base+"/quote", input).AssertOK().AssertJSONPath("total", "432.00").AssertJSONPath("tax_at_property", "40.00")
	input["nationality"] = "MY"
	client.PostJSON(fx.base+"/quote", input).AssertOK().AssertJSONPath("total", "432.00").AssertJSONPath("tax_at_property", "0.00")
	quote := fx.quote(t, client)
	_, err = db.Exec(ctx, "update rate_plans set nightly_rate = 210 where id = ?", fx.plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON(fx.base+"/holds", fx.holdInput(quote)).AssertStatus(http.StatusConflict).AssertJSONPath("error.current_total", "453.60")
	client.AssertDatabaseEmpty("booking_holds")
}

func TestBookingHoldReservesAndExpiresInventory(t *testing.T) {
	client := tests.New(t)
	fx := newDirectBooking(t, client)
	fx.publish(t, client)
	input := fx.holdInput(fx.quote(t, client))
	created := client.PostJSON(fx.base+"/holds", input).AssertStatus(http.StatusCreated)
	var hold struct{ Token string }
	if err := json.Unmarshal([]byte(created.Body), &hold); err != nil || len(hold.Token) != 64 {
		t.Fatalf("unexpected hold response: %s (%v)", created.Body, err)
	}
	client.PostJSON(fx.base+"/holds", input).AssertStatus(http.StatusConflict).AssertJSONPath("error.code", "not_available")
	arrive, _ := date.Parse("2026-10-20")
	depart := arrive.AddDays(2)
	ctx := client.Context()
	free, err := inventory.FreeUnits(ctx, fx.prop.ID, fx.kind.ID, arrive, depart)
	if err != nil || len(free) != 0 {
		t.Fatalf("held unit returned from inventory: %v (%v)", free, err)
	}
	client.Travel(21 * time.Minute)
	client.Get(fmt.Sprintf("%s/holds/%s", fx.base, hold.Token)).AssertOK().AssertJSONPath("hold.status", "expired")
	for i := 0; i < 2; i++ {
		if err := booking.ExpireBookingHolds(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	client.AssertDatabaseHas("booking_holds", db.Values{"property_id": fx.prop.ID, "status": "expired"})
	client.PostJSON(fx.base+"/holds", input).AssertStatus(http.StatusCreated)
}
