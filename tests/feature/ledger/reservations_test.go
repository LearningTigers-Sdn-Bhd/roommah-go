package ledger_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestBookingSourcesReservationShortCodeRemarksAndGuests(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	if err := ledger.SeedBookingSources(client.Context(), &prop); err != nil {
		t.Fatal(err)
	}

	// Create OTA booking source; OTA booking requires external_reference.
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/settings/booking-sources", url.Values{
		"name": {"Airbnb"}, "type": {"ota"}, "badge_letters": {"AB"}, "badge_color": {"pink"},
	}).AssertRedirect("/p/" + prop.Code + "/settings/booking-sources")

	airbnb, err := model.Query[models.BookingSource]().WhereEq("property_id", prop.ID).WhereEq("name", "Airbnb").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	ut, _ := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{Name: "Loft", MaxAdults: 2, BaseOccupancy: 2})
	_, _ = inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: ut.ID, Name: "L-1"})
	plan, _ := inventory.CreateRatePlan(client.Context(), &prop, &owner, inventory.RatePlanInput{
		Name: "Basic", NightlyRate: numeric.MustParse("300.00"), UnitTypeIDs: []int64{ut.ID},
	})

	// Missing external_reference refused for OTA source.
	client.ActingAs(&owner).From("/p/"+prop.Code+"/stays/create").Post("/p/"+prop.Code+"/stays", url.Values{
		"unit_type_id": {fixtures.Itoa(ut.ID)}, "rate_plan_id": {fixtures.Itoa(plan.ID)}, "booking_source_id": {fixtures.Itoa(airbnb.ID)},
		"arrival_date": {prop.BusinessDate.String()}, "departure_date": {prop.BusinessDate.AddDays(2).String()},
		"adults": {"2"}, "guest_name": {"Farah"},
	}).AssertInvalid("external_reference")

	// With external_reference succeeds, generates short_code, blocks deleting in-use source.
	client.ActingAs(&owner).Post("/p/"+prop.Code+"/stays", url.Values{
		"unit_type_id": {fixtures.Itoa(ut.ID)}, "rate_plan_id": {fixtures.Itoa(plan.ID)}, "booking_source_id": {fixtures.Itoa(airbnb.ID)},
		"external_reference": {"HM123456"},
		"arrival_date":       {prop.BusinessDate.String()}, "departure_date": {prop.BusinessDate.AddDays(2).String()},
		"adults": {"2"}, "guest_name": {"Farah"},
	}).AssertRedirectContains("/folio")

	stay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).First(client.Context())
	if err != nil || stay.ShortCode == nil || len(*stay.ShortCode) != 6 {
		t.Fatalf("expected 6-char short_code, got %+v (err=%v)", stay.ShortCode, err)
	}
	client.ActingAs(&owner).From("/p/" + prop.Code + "/settings/booking-sources").
		Delete("/p/" + prop.Code + "/settings/booking-sources/" + fixtures.Itoa(airbnb.ID)).AssertInvalid("name")

	// Save remarks; dietary text must NOT appear in activity_logs.
	client.ActingAs(&owner).PutJSON("/p/"+prop.Code+"/stays/"+fixtures.Itoa(stay.ID)+"/remarks", map[string]string{
		"dietary": "Severe prawn allergy", "housekeeping": "Extra pillows",
	}).AssertRedirect("/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID))

	leaks, err := db.SelectOne[int64](client.Context(), "select count(*) from activity_logs where properties::text like '%prawn%'")
	if err != nil || leaks > 0 {
		t.Fatalf("dietary remark text leaked into activity_logs")
	}

	// Change guests & view summary/page.
	g2, _ := ledger.CreateGuest(client.Context(), &prop, &owner, ledger.GuestInput{Name: "Hafiz"})
	client.ActingAs(&owner).PutJSON("/p/"+prop.Code+"/stays/"+fixtures.Itoa(stay.ID)+"/guests", map[string]any{
		"primary_guest_id": g2.ID, "guest_ids": []int64{g2.ID, stay.GuestID},
	}).AssertRedirect("/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID))

	client.ActingAs(&owner).Get("/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID)).AssertOK().AssertInertia("Stays/Show")
	client.ActingAs(&owner).Get("/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID) + "/summary").AssertOK()
}

func TestChangeNightPriceScheduledChargedAndComplimentaryMatchesEstatell(t *testing.T) {
	client := tests.New(t)
	prop := client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, client, prop, models.RoleOwner)
	tax := models.Tax{PropertyID: prop.ID, Name: "Service Tax", Code: "SST", RateType: models.TaxRatePercent, Rate: numeric.MustParse("8.00"), Enabled: true}
	_ = model.Create(client.Context(), &tax)
	fixtures.LinkTax(t, client, prop.ID, tax.ID, "unit_revenue")
	ut, _ := inventory.CreateUnitType(client.Context(), &prop, &owner, inventory.UnitTypeInput{Name: "Deluxe", MaxAdults: 2, BaseOccupancy: 2})
	u, _ := inventory.CreateUnit(client.Context(), &prop, &owner, inventory.UnitInput{UnitTypeID: ut.ID, Name: "D-1"})
	plan, _ := inventory.CreateRatePlan(client.Context(), &prop, &owner, inventory.RatePlanInput{
		Name: "Standard", NightlyRate: numeric.MustParse("300.00"), UnitTypeIDs: []int64{ut.ID},
	})
	stay, err := ledger.CreateStay(client.Context(), &prop, &owner, ledger.CreateStayInput{
		UnitTypeID: ut.ID, UnitID: &u.ID, RatePlanID: plan.ID,
		ArrivalDate: prop.BusinessDate, DepartureDate: prop.BusinessDate.AddDays(2), Adults: 2, GuestName: "Tan",
	})
	if err != nil {
		t.Fatal(err)
	}
	nights, _ := model.Query[models.StayNight]().WhereEq("stay_id", stay.ID).OrderBy("date").Get(client.Context())

	// 1. Scheduled night 2: 300.00 -> 220.00 updates stay_nights only, posts nothing.
	client.ActingAs(&owner).PostJSON("/p/"+prop.Code+"/stays/"+fixtures.Itoa(stay.ID)+"/night-prices", map[string]any{
		"night_ids": []int64{nights[1].ID}, "price": "220.00", "reason": "Corporate rate agreed",
	}).AssertRedirect("/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID))

	n2, _ := model.Find[models.StayNight](client.Context(), nights[1].ID)
	if n2.Amount.String() != "220.00" || n2.OverrideAmount == nil || n2.OverrideAmount.String() != "220.00" {
		t.Fatalf("expected scheduled night override 220.00, got %+v", n2)
	}
	client.AssertDatabaseEmpty("folio_lines")

	// 2. Post night 1 (300.00 + 8% = 324.00), advance business date, then change night 1 -> 220.00 (220 + 17.60 = 237.60).
	if _, err := ledger.PostNightCharge(client.Context(), &prop, &owner, stay.ID, &nights[0].Date); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.RunNightAudit(client.Context(), &prop, &owner, models.AuditTriggerManual, false, ""); err != nil {
		t.Fatal(err)
	}
	prop, _ = model.Find[models.Property](client.Context(), prop.ID)
	client.ActingAs(&owner).PostJSON("/p/"+prop.Code+"/stays/"+fixtures.Itoa(stay.ID)+"/night-prices", map[string]any{
		"night_ids": []int64{nights[0].ID}, "price": "220.00", "reason": "Corporate rate agreed",
	}).AssertRedirect("/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID))

	folio, _ := model.Query[models.Folio]().WhereEq("stay_id", stay.ID).First(client.Context())
	bal, _ := ledger.FolioBalance(client.Context(), folio.ID)
	if bal.String() != "237.60" {
		t.Fatalf("expected corrected folio balance 237.60 (220 + 8%%), got %s", bal)
	}

	// 3. Second change on charged night 1 -> complimentary 0.00 uses :fix:2 and nets balance to 0.00.
	client.ActingAs(&owner).PostJSON("/p/"+prop.Code+"/stays/"+fixtures.Itoa(stay.ID)+"/night-prices", map[string]any{
		"night_ids": []int64{nights[0].ID}, "price": "0.00", "reason": "Complimentary stay",
	}).AssertRedirect("/p/" + prop.Code + "/stays/" + fixtures.Itoa(stay.ID))

	bal2, _ := ledger.FolioBalance(client.Context(), folio.ID)
	if bal2.String() != "0.00" {
		t.Fatalf("expected 0.00 balance after complimentary fix, got %s", bal2)
	}
	fix2, err := model.Query[models.FolioLine]().WhereEq("idempotency_key", "night:"+fixtures.Itoa(nights[0].ID)+":fix:2").First(client.Context())
	if err != nil || !strings.HasSuffix(fix2.Description, "corrected") {
		t.Fatalf("expected :fix:2 corrected line, got %+v (err=%v)", fix2, err)
	}

	// Activity logged for every night price change.
	actCount, _ := db.SelectOne[int64](client.Context(), "select count(*) from activity_logs where event = 'reservation.night_price_changed' and subject_id = ?", stay.ID)
	if actCount != 3 {
		t.Fatalf("expected 3 reservation.night_price_changed logs, got %d", actCount)
	}
}

func TestReservationPermissionsAndCrossPropertyIsolation(t *testing.T) {
	client := tests.New(t)
	propA := client.Create(factories.Property)
	propB := client.Create(factories.Property)
	ownerA := fixtures.CreateStaffWithRole(t, client, propA, models.RoleOwner)
	ownerB := fixtures.CreateStaffWithRole(t, client, propB, models.RoleOwner)
	opsA := fixtures.CreateStaffWithRole(t, client, propA, models.RoleOperations)
	cleanerA := fixtures.CreateStaffWithRole(t, client, propA, models.RoleCleaning)

	utB, _ := inventory.CreateUnitType(client.Context(), &propB, &ownerB, inventory.UnitTypeInput{Name: "B", MaxAdults: 2, BaseOccupancy: 2})
	uB, _ := inventory.CreateUnit(client.Context(), &propB, &ownerB, inventory.UnitInput{UnitTypeID: utB.ID, Name: "B-1"})
	planB, _ := inventory.CreateRatePlan(client.Context(), &propB, &ownerB, inventory.RatePlanInput{
		Name: "B", NightlyRate: numeric.MustParse("100.00"), UnitTypeIDs: []int64{utB.ID},
	})
	stayB, _ := ledger.CreateStay(client.Context(), &propB, &ownerB, ledger.CreateStayInput{
		UnitTypeID: utB.ID, UnitID: &uB.ID, RatePlanID: planB.ID,
		ArrivalDate: propB.BusinessDate, DepartureDate: propB.BusinessDate.AddDays(1), Adults: 1, GuestName: "Bob",
	})
	srcB, _ := ledger.CreateBookingSource(client.Context(), &propB, &ownerB, ledger.BookingSourceInput{Name: "WalkB", Type: models.SourceDirect})

	// Missing permission -> 403 (Operations lacks reservations.change-price & settings.manage; Cleaner lacks reservations.view).
	client.ActingAs(&cleanerA).Get("/p/" + propA.Code + "/stays/" + fixtures.Itoa(stayB.ID)).AssertStatus(403)
	client.ActingAs(&cleanerA).Get("/p/" + propA.Code + "/stays/" + fixtures.Itoa(stayB.ID) + "/summary").AssertStatus(403)
	client.ActingAs(&opsA).PostJSON("/p/"+propA.Code+"/stays/"+fixtures.Itoa(stayB.ID)+"/night-prices", map[string]any{"price": "100.00", "reason": "x"}).AssertStatus(403)
	client.ActingAs(&opsA).Get("/p/" + propA.Code + "/settings/booking-sources").AssertStatus(403)

	// Cross-property -> 404.
	client.ActingAs(&ownerA).Get("/p/" + propA.Code + "/stays/" + fixtures.Itoa(stayB.ID)).AssertNotFound()
	client.ActingAs(&ownerA).Get("/p/" + propA.Code + "/stays/" + fixtures.Itoa(stayB.ID) + "/summary").AssertNotFound()
	client.ActingAs(&ownerA).PutJSON("/p/"+propA.Code+"/stays/"+fixtures.Itoa(stayB.ID)+"/remarks", map[string]string{"dietary": "x"}).AssertNotFound()
	client.ActingAs(&ownerA).PostJSON("/p/"+propA.Code+"/stays/"+fixtures.Itoa(stayB.ID)+"/status", map[string]string{"status": "checked_in"}).AssertNotFound()
	client.ActingAs(&ownerA).PostJSON("/p/"+propA.Code+"/stays/"+fixtures.Itoa(stayB.ID)+"/night-prices", map[string]any{"night_ids": []int64{1}, "price": "50.00", "reason": "x"}).AssertNotFound()
	client.ActingAs(&ownerA).Delete("/p/" + propA.Code + "/settings/booking-sources/" + fixtures.Itoa(srcB.ID)).AssertNotFound()
}
