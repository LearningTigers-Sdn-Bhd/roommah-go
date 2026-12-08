package portal_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
)

func TestPortalTourismTaxUsesTheLeadGuestOnEachUnit(t *testing.T) {
	f := newPortalFixture(t)
	f.ready(t)
	ctx := f.client.Context()
	f.prop.CountryCode = "MY"
	f.exec(t, "update properties set country_code = 'MY' where id = ?", f.prop.ID)
	f.exec(t, "update taxes set enabled = false where property_id = ?", f.prop.ID)
	kind := f.client.Create(factories.UnitType.For("property", f.prop))
	for range 2 {
		f.client.Create(factories.Unit.For("property", f.prop).For("unit_type", kind))
	}
	plan := newPortalRate(t, f, "Company rate", kind, models.RatePlanAllCompanies, true)
	tax := f.client.Create(factories.Tax.For("property", f.prop), func(tax *models.Tax) {
		tax.Name, tax.RateType, tax.Rate = "Portal tourism tax", models.TaxRateFlat, numeric.MustParse("10.00")
		tax.ForeignGuestsOnly, tax.Enabled, tax.CollectAtCheckIn = true, true, true
	})
	f.exec(t, `insert into tax_transaction_codes (tax_id, transaction_code_id)
		select ?, id from transaction_codes where property_id = ? and system_key = 'unit_revenue'`, tax.ID, f.prop.ID)
	base := f.base() + "/bookings"
	line := map[string]any{
		"rate_plan_id": plan.ID, "unit_type_id": kind.ID, "rooms": 2, "adults": 2,
		"guests": []map[string]string{
			{"name": "Tan", "nationality_code": "MY"},
			{"name": "Wang", "nationality_code": "CN", "id_type": "passport", "id_number": "A1234567"},
		},
	}
	f.client.ActingAs(&f.user).PostJSON(base, map[string]any{
		"arrival_date": "2026-10-20", "departure_date": "2026-10-22", "expected_total": "400.00", "lines": []any{line},
	}).AssertRedirectContains(base + "/")
	group, err := model.Query[models.StayGroup]().WhereEq("property_id", f.prop.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	bill, err := ledger.BuildAgentBill(ctx, &f.prop, group)
	if err != nil || bill.Agent.Total.String() != "400.00" || bill.Guest.Total.String() != "20.00" {
		t.Fatalf("expected MYR 400.00 for the company and MYR 20.00 in tourism tax for the foreign guest: %+v, %v", bill, err)
	}
	guests, err := db.Select[string](ctx, `select g.name from guests g
		join stays s on s.property_id = g.property_id and s.guest_id = g.id
		where s.property_id = ? and s.stay_group_id = ? order by s.id`, f.prop.ID, group.ID)
	if err != nil || len(guests) != 2 || guests[0] != "Tan" || guests[1] != "Wang" {
		t.Fatalf("units did not keep their lead guests: %v %v", guests, err)
	}
	doc, err := model.Query[models.GuestIdentityDocument]().WhereEq("property_id", f.prop.ID).First(ctx)
	if err != nil || doc.NumberLast4 != "4567" || doc.NumberEncrypted == "A1234567" {
		t.Fatalf("guest ID was not saved securely: %v", err)
	}
	f.client.ActingAs(&f.user).Get(f.bookingURL(group) + "/guests").AssertOK().AssertDontSee("A1234567")
}
