package portal_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
)

func newPortalRate(t *testing.T, f portalFixture, name string, unit models.UnitType, access models.RatePlanCompanyAccess, portal bool) models.RatePlan {
	t.Helper()
	ctx := f.client.Context()
	plan, err := inventory.CreateRatePlan(ctx, &f.prop, &f.staff, inventory.RatePlanInput{
		Name: name, NightlyRate: numeric.MustParse("100.00"), UnitTypeIDs: []int64{unit.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := inventory.SetRatePlanCompanyAccess(ctx, f.prop.ID, &f.staff, plan.ID, inventory.RatePlanCompanySettings{
		Access: access, AtDesk: true, InPortal: portal,
	}); err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestPortalOffersBookingGuestsAndCancel(t *testing.T) {
	f := newPortalFixture(t)
	f.ready(t)
	f.openBusinessDate(t)
	ctx := f.client.Context()
	f.exec(t, "update taxes set enabled = false where property_id = ?", f.prop.ID)
	unit := f.client.Create(factories.UnitType.For("property", f.prop), func(unit *models.UnitType) {
		unit.MaxAdults, unit.MaxChildren = 2, 2
	})
	f.client.Create(factories.Unit.For("property", f.prop).For("unit_type", unit))
	plan := newPortalRate(t, f, "Company rate", unit, models.RatePlanAllCompanies, true)
	desk := newPortalRate(t, f, "Desk rate", unit, models.RatePlanAllCompanies, false)
	code := models.TransactionCode{PropertyID: f.prop.ID, Code: "PORTAL-CLEAN", Name: "Cleaning fee",
		Kind: models.TransactionCharge, Category: models.CatCleaning}
	mustCreate(t, f.client, &code)
	mustCreate(t, f.client, &models.ChargeItem{PropertyID: f.prop.ID, TransactionCodeID: code.ID, Name: "Cleaning fee",
		DefaultAmount: new(numeric.MustParse("10.00")), ChargingUnit: models.ChargingPerStay, AutoAdd: true, Active: true})

	portal := f.client.ActingAs(&f.user)
	base := f.base() + "/bookings"
	portal.Get(base + "/new").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("plans", 1).Equals("plans.0.id", plan.ID)
	})
	offer := map[string]any{
		"arrival_date": "2026-10-23", "departure_date": "2026-10-25", "adults": 2, "rooms": 1, "rate_plan_id": desk.ID,
	}
	portal.PostJSON(base+"/offers", offer).AssertStatus(422)
	offer["rate_plan_id"] = plan.ID
	portal.PostJSON(base+"/offers", offer).AssertOK().AssertJSONPath("offers.0.total", "210.00")
	line := map[string]any{"rate_plan_id": plan.ID, "unit_type_id": unit.ID, "rooms": 1, "adults": 2,
		"guests": []map[string]string{{"name": "Tan Wei Ming", "nationality_code": "MY"}}}
	input := map[string]any{"arrival_date": offer["arrival_date"], "departure_date": offer["departure_date"],
		"expected_total": "200.00", "external_reference": "BT-2026-118", "lines": []any{line}}
	portal.From(base+"/new").PostJSON(base, input).AssertInvalid("expected_total")
	f.client.AssertDatabaseEmpty("stay_groups")
	f.client.AssertDatabaseEmpty("guests")

	f.exec(t, "update companies set credit_limit = 209.00 where id = ?", f.company.ID)
	input["expected_total"] = "210.00"
	portal.From(base+"/new").PostJSON(base, input).AssertInvalid("booking")
	f.client.AssertDatabaseEmpty("stay_groups")
	f.exec(t, "update companies set credit_limit = 210.00 where id = ?", f.company.ID)
	portal.PostJSON(base, input).AssertRedirectContains(base + "/")
	group, err := model.Query[models.StayGroup]().WhereEq("property_id", f.prop.ID).First(ctx)
	if err != nil || group.CompanyID == nil || *group.CompanyID != f.company.ID || group.BillingMode != models.BillingMasterPays {
		t.Fatalf("booking has wrong billing or company: %+v, %v", group, err)
	}
	assertBookedGuestsAndCancel(t, f, group)
}

func assertBookedGuestsAndCancel(t *testing.T, f portalFixture, group models.StayGroup) {
	t.Helper()
	ctx := f.client.Context()
	portal := f.client.ActingAs(&f.user)
	source, err := model.Find[models.BookingSource](ctx, *group.BookingSourceID)
	if err != nil || source.Type != models.SourceCompany {
		t.Fatalf("booking source = %+v, %v", source, err)
	}
	bill, err := ledger.BuildAgentBill(ctx, &f.prop, group)
	if err != nil || bill.Agent.Total.String() != "210.00" || bill.Guest.Total.Sign() != 0 {
		t.Fatalf("room and auto-add item should be on the company folio: %+v, %v", bill, err)
	}
	stay, err := model.Query[models.Stay]().WhereEq("property_id", f.prop.ID).WhereEq("stay_group_id", group.ID).First(ctx)
	if err != nil || stay.Status != models.StayConfirmed {
		t.Fatalf("unit not confirmed: %+v, %v", stay, err)
	}
	path := f.bookingURL(group)
	portal.Get(path + "/guests").AssertOK().AssertInertia("Portal/Booking")
	portal.Put(fmt.Sprintf("%s/guests/%d", path, stay.GuestID), url.Values{
		"stay_id": {fmt.Sprint(stay.ID)}, "name": {"Tan Wei Ming Jr"}, "nationality_code": {"MY"},
	}).AssertRedirect(path + "/guests")
	portal.Post(path+"/guests", url.Values{"stay_id": {fmt.Sprint(stay.ID)}, "name": {"A colleague"}}).
		AssertRedirect(path + "/guests")
	portal.Post(path+"/cancel", nil).AssertRedirect(path)
	saved, err := model.Find[models.Stay](ctx, stay.ID)
	if err != nil || saved.Status != models.StayCancelled {
		t.Fatalf("free cancellation did not release the unit: %+v, %v", saved, err)
	}
}

func TestPortalCancellationRequestAfterCutoffIsIdempotent(t *testing.T) {
	f := newPortalFixture(t)
	f.ready(t)
	group, _ := f.group(t, f.company.ID, "")
	ctx := f.client.Context()
	stay := f.client.Create(factories.Stay.For("property", f.prop), func(s *models.Stay) {
		s.StayGroupID, s.GuestID = &group.ID, group.BookerID
		s.ArrivalDate, s.DepartureDate = f.prop.BusinessDate.AddDays(6), f.prop.BusinessDate.AddDays(8)
	})
	path := f.bookingURL(group)
	portal := f.client.ActingAs(&f.user)
	portal.From(path).Post(path+"/cancel", nil).AssertInvalid("cancellation")
	for range 2 {
		portal.Post(path+"/cancellation-requests", nil).AssertRedirect(path)
	}
	saved, err := model.Find[models.StayGroup](ctx, group.ID)
	if err != nil || saved.CancellationRequestedAt == nil || *saved.CancellationRequestedBy != f.user.ID {
		t.Fatalf("cancellation request was not recorded: %+v, %v", saved, err)
	}
	count, err := db.SelectOne[int](ctx, `select count(*) from activity_logs where property_id = ?
		and event = 'portal.cancellation-requested' and subject_id = ?`, f.prop.ID, group.ID)
	if err != nil || count != 1 {
		t.Fatalf("request activity was duplicated: %d, %v", count, err)
	}
	confirmed, err := model.Find[models.Stay](ctx, stay.ID)
	if err != nil || confirmed.Status != models.StayConfirmed {
		t.Fatalf("request changed the booking status: %+v, %v", confirmed, err)
	}
}
