package cityledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestCreditOverrideOnCompanyChange(t *testing.T) {
	f := setupAr(t, "")
	target := f.client.Create(factories.Company.For("property", f.prop), func(c *models.Company) {
		c.CreditLimit = new(numeric.MustParse("50.00"))
	})
	active := f.stay(t, models.StayConfirmed)
	cancelled := creditTestStay(t, f, active, f.group.ID, models.StayCancelled, "Cancelled unit")
	addCreditTestNight(t, f, active, "100.00")
	posted := models.StayNight{StayID: active.ID, Date: active.ArrivalDate.AddDays(1), RatePlanID: active.RatePlanID,
		BaseAmount: numeric.MustParse("200.00"), Amount: numeric.MustParse("200.00")}
	mustArCreate(t, f.client, &posted)
	f.line(t, f.folio, "200.00", func(l *models.FolioLine) { l.SourceType, l.SourceID = new("stay_night"), &posted.ID })
	addCreditTestNight(t, f, cancelled, "500.00")
	url := fmt.Sprintf("/p/%s/stay-groups/%d/company", f.prop.Code, f.group.ID)
	client := f.client.ActingAs(&f.actor)
	data := map[string]any{"company_id": target.ID}
	client.PutJSON(url, data).AssertInvalid("credit_override_reason")
	data["credit_override_reason"] = "  "
	client.PutJSON(url, data).AssertInvalid("credit_override_reason")
	data["credit_override_reason"] = " Owner agreed "
	ops := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleOperations)
	f.client.ActingAs(&ops).PutJSON(url, data).AssertInvalid("credit_override_reason")
	f.client.AssertDatabaseHas("stay_groups", db.Values{"id": f.group.ID, "company_id": f.company.ID})
	f.client.AssertDatabaseMissing("activity_logs", db.Values{"event": "credit.overridden", "subject_id": target.ID})

	client.PutJSON(url, data).AssertRedirect(fmt.Sprintf("/p/%s/stay-groups/%d", f.prop.Code, f.group.ID))
	client.AssertDatabaseHas("stay_groups", db.Values{"id": f.group.ID, "company_id": target.ID})
	assertCreditOverride(t, f, target.ID, "change_reservation_company", "0.00", "50.00", "100.00", "Owner agreed")
	client.PutJSON(url, map[string]any{"company_id": nil}).AssertRedirect(fmt.Sprintf("/p/%s/stay-groups/%d", f.prop.Code, f.group.ID))
	client.AssertDatabaseHas("stay_groups", db.Values{"id": f.group.ID, "company_id": nil})
}

func TestCreditCheckInUsesExistingExposure(t *testing.T) {
	f := setupAr(t, "")
	stay := f.stay(t, models.StayConfirmed)
	f.arInvoice(t, "900.00", "")
	f.exec(t, "update companies set credit_limit = 800 where id = ?", f.company.ID)
	url := fmt.Sprintf("/p/%s/stays/%d/status", f.prop.Code, stay.ID)
	data := map[string]string{"status": string(models.StayCheckedIn)}
	owner := f.client.ActingAs(&f.actor)
	owner.PostJSON(url, data).AssertInvalid("credit_override_reason")
	f.client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": models.StayConfirmed})
	data["credit_override_reason"] = "Approved on arrival"
	manager := fixtures.CreateStaffWithRole(t, f.client, f.prop, models.RoleManager)
	f.client.ActingAs(&manager).PostJSON(url, data).AssertRedirect(fmt.Sprintf("/p/%s/stays/%d", f.prop.Code, stay.ID))
	f.client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": models.StayCheckedIn})
	assertCreditOverride(t, f, f.company.ID, "check_in", "900.00", "800.00", "0.00", "Approved on arrival")
}

func TestCreditBookingUsesTaxAndRollsBack(t *testing.T) {
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	ctx := client.Context()
	fx.Plan.NightlyRate = numeric.MustParse("880.00")
	if err := model.Save(ctx, &fx.Plan); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update taxes set rate = 18 where property_id = ?", fx.Prop.ID); err != nil {
		t.Fatal(err)
	}
	company := client.Create(factories.Company.For("property", fx.Prop), func(c *models.Company) {
		c.CreditLimit = new(numeric.MustParse("1000.00"))
	})
	base := fmt.Sprintf("/p/%s/stays", fx.Prop.Code)
	body := creditTestUnit(fx, fx.UnitA.ID)
	body["company_id"], body["guest_name"] = company.ID, "Company Traveller"
	owner := client.ActingAs(&fx.User)
	owner.PostJSON(base, body).AssertInvalid("credit_override_reason")
	client.AssertDatabaseMissing("stays", db.Values{"property_id": fx.Prop.ID})
	client.AssertDatabaseMissing("stay_groups", db.Values{"property_id": fx.Prop.ID})
	body["credit_override_reason"] = "Approved by owner"
	owner.PostJSON(base, body).AssertRedirectContains("/folio")
	f := arFixture{client: client, prop: fx.Prop}
	assertCreditOverride(t, f, company.ID, "create_reservation", "0.00", "1000.00", "1038.40", "Approved by owner")
}

func TestCreditGroupBookingIncludesAllUnitsAndAddOns(t *testing.T) {
	client := tests.New(t)
	fx := fixtures.CreateStayFixture(client)
	base := "/p/" + fx.Prop.Code
	guest := client.Create(factories.Guest.For("property", fx.Prop))
	company := client.Create(factories.Company.For("property", fx.Prop), func(c *models.Company) {
		c.CreditLimit = new(numeric.MustParse("650.00"))
	})
	owner := client.ActingAs(&fx.User)
	owner.PostJSON(base+"/settings/charge-items", map[string]any{
		"name": "Breakfast", "code": "BRK", "default_amount": "20.00",
		"charging_unit": models.ChargingPerStay, "active": true,
	}).AssertRedirect(base + "/settings/catalogues")
	item, err := model.Query[models.ChargeItem]().WhereEq("property_id", fx.Prop.ID).WhereEq("name", "Breakfast").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	a, b := creditTestUnit(fx, fx.UnitA.ID), creditTestUnit(fx, fx.UnitB.ID)
	a["add_ons"] = []map[string]any{{"charge_item_id": item.ID}}
	body := map[string]any{"booker_id": guest.ID, "billing_mode": models.BillingMasterPays, "company_id": company.ID, "units": []any{a, b}}
	owner.PostJSON(base+"/stay-groups", body).AssertInvalid("credit_override_reason")
	client.AssertDatabaseMissing("stay_groups", db.Values{"property_id": fx.Prop.ID})
	body["credit_override_reason"] = "Group approved"
	owner.PostJSON(base+"/stay-groups", body).AssertRedirectContains("/stay-groups/")
	f := arFixture{client: client, prop: fx.Prop}
	assertCreditOverride(t, f, company.ID, "create_reservation", "0.00", "650.00", "668.00", "Group approved")
}

func creditTestUnit(f fixtures.StayFixture, unitID int64) map[string]any {
	return map[string]any{
		"unit_type_id": f.UnitType.ID, "unit_id": unitID, "rate_plan_id": f.Plan.ID, "adults": 1,
		"arrival_date": f.Prop.BusinessDate.String(), "departure_date": f.Prop.BusinessDate.AddDays(1).String(),
	}
}

func addCreditTestNight(t *testing.T, f arFixture, stay models.Stay, amount string) {
	t.Helper()
	value := numeric.MustParse(amount)
	mustArCreate(t, f.client, &models.StayNight{StayID: stay.ID, Date: stay.ArrivalDate, RatePlanID: stay.RatePlanID, BaseAmount: value.Add(numeric.FromInt(25)), DiscountAmount: numeric.FromInt(25), Amount: value})
}

func assertCreditOverride(t *testing.T, f arFixture, companyID int64, action, exposure, limit, amount, reason string) {
	t.Helper()
	props, err := db.SelectOne[db.JSON[map[string]string]](f.client.Context(), `select properties from activity_logs
        where property_id = ? and subject_type = 'company' and subject_id = ? and event = 'credit.overridden'`, f.prop.ID, companyID)
	if err != nil {
		t.Fatal(err)
	}
	for key, expected := range map[string]string{"action": action, "exposure": exposure, "limit": limit, "amount": amount, "reason": reason} {
		if got := props.V[key]; got != expected {
			t.Errorf("credit override %s = %q, want %q (%+v)", key, got, expected, props.V)
		}
	}
}

func creditTestStay(t *testing.T, f arFixture, template models.Stay, groupID int64, status models.StayStatus, reference string) models.Stay {
	t.Helper()
	stay := models.Stay{PropertyID: f.prop.ID, StayGroupID: &groupID, GuestID: template.GuestID,
		UnitTypeID: template.UnitTypeID, RatePlanID: template.RatePlanID, ArrivalDate: template.ArrivalDate,
		DepartureDate: template.DepartureDate, Adults: 1, Status: status, Reference: reference}
	mustArCreate(t, f.client, &stay)
	return stay
}
