package reports_test

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/reports"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func seedGuestWithDoc(t *testing.T, client *laraveltest.Client, prop models.Property, g models.Guest, docType models.IdentityDocumentType, docNum string) models.Guest {
	t.Helper()
	ctx := client.Context()
	g.PropertyID = prop.ID
	if err := model.Create(ctx, &g); err != nil {
		t.Fatal(err)
	}
	if docNum != "" {
		enc, err := crypt.EncryptString(ctx, docNum)
		if err != nil {
			t.Fatal(err)
		}
		last4 := docNum
		if len(last4) > 4 {
			last4 = last4[len(last4)-4:]
		}
		doc := models.GuestIdentityDocument{
			PropertyID: prop.ID, GuestID: g.ID, DocType: docType,
			NumberEncrypted: enc, NumberBlindIndex: "bi-" + fixtures.Itoa(g.ID) + "-" + last4, NumberLast4: last4,
			IssuingCountryCode: g.NationalityCode,
		}
		if err := model.Create(ctx, &doc); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

func seedReportStay(t *testing.T, client *laraveltest.Client, prop models.Property, unit models.Unit, guest models.Guest, arr, dep date.Date, status models.StayStatus, checkedIn *time.Time) models.Stay {
	t.Helper()
	rp := client.Create(factories.RatePlan.For("property", prop).For("unit_type", models.UnitType{ID: unit.UnitTypeID}))
	stay := models.Stay{
		PropertyID: prop.ID, Reference: "REP-" + fixtures.Itoa(guest.ID) + "-" + arr.Format("20060102"),
		GuestID: guest.ID, UnitTypeID: unit.UnitTypeID, UnitID: new(unit.ID),
		RatePlanID: rp.ID, ArrivalDate: arr, DepartureDate: dep,
		Adults: 2, Children: 1, Status: status, CheckedInAt: checkedIn,
	}
	if err := model.Create(client.Context(), &stay); err != nil {
		t.Fatal(err)
	}
	return stay
}

func TestLegalReportsPermissionsAndCrossPropertyIsolation(t *testing.T) {
	client := tests.New(t)
	propA, managerA, _, _ := fixtures.SeedUnitOwnerWorld(t, client)
	propB, _, _, _ := fixtures.SeedUnitOwnerWorld(t, client)
	opsA := fixtures.CreateStaffWithRole(t, client, propA, models.RoleOperations)

	for _, path := range []string{"/reports/police", "/reports/non-national-guests", "/reports/tourism-tax"} {
		client.ActingAs(&opsA).Get("/p/" + propA.Code + path).AssertStatus(403)
		client.ActingAs(&opsA).Post("/p/"+propA.Code+path+"/export", nil).AssertStatus(403)
		client.ActingAs(&managerA).Get("/p/" + propB.Code + path).AssertStatus(404)
		client.ActingAs(&managerA).Post("/p/"+propB.Code+path+"/export", nil).AssertStatus(404)
	}
}

func TestPoliceReportMaskingDecryptionTZAndCSVFormulaGuard(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, manager, u1, u2 := fixtures.SeedUnitOwnerWorld(t, client)
	prop.CountryCode = "MY"
	prop.BusinessDate = date.Date{Year: 2027, Month: 5, Day: 12}
	_ = model.Save(ctx, &prop)
	setting, _ := core.EnsurePropertySettings(ctx, prop.ID)
	setting.TimeZone = "Asia/Kuala_Lumpur"
	_ = model.Save(ctx, &setting)
	finance := fixtures.CreateStaffWithRole(t, client, prop, models.RoleFinance)

	gForeign := seedGuestWithDoc(t, client, prop, models.Guest{
		Name: "=CMD|' /C calc'!A0", NationalityCode: new("SG"), Phone: new("+60123456789"),
		AddressLine1: new("-12 Jalan Ampang"), Email: new("@evil.test"),
	}, models.DocPassport, "P88776655")
	gLocal := seedGuestWithDoc(t, client, prop, models.Guest{Name: "Aiman Local", NationalityCode: new("MY")}, models.DocMyKad, "900101145566")
	gConfirmed := seedGuestWithDoc(t, client, prop, models.Guest{Name: "Not Arrived", NationalityCode: new("US")}, models.DocPassport, "US11112222")

	// UTC 16:30 on May 10 = 00:30 on May 11 in Asia/Kuala_Lumpur (+08:00)!
	checkInUTC := time.Date(2027, 5, 10, 16, 30, 0, 0, time.UTC)
	seedReportStay(t, client, prop, u1, gForeign, date.Date{Year: 2027, Month: 5, Day: 10}, date.Date{Year: 2027, Month: 5, Day: 12}, models.StayCheckedIn, &checkInUTC)
	seedReportStay(t, client, prop, u2, gLocal, date.Date{Year: 2027, Month: 5, Day: 10}, date.Date{Year: 2027, Month: 5, Day: 12}, models.StayCheckedOut, &checkInUTC)
	seedReportStay(t, client, prop, u2, gConfirmed, date.Date{Year: 2027, Month: 5, Day: 10}, date.Date{Year: 2027, Month: 5, Day: 12}, models.StayConfirmed, nil)

	// Finance (reports.view only) sees masked doc on page AND CSV export; confirmed guest excluded.
	finPage := client.ActingAs(&finance).Get("/p/" + prop.Code + "/reports/police?from=2027-05-10&to=2027-05-12").AssertOK().AssertInertia("Reports/Police")
	if !strings.Contains(finPage.Body, "•••• 6655") || strings.Contains(finPage.Body, "P88776655") || strings.Contains(finPage.Body, "Not Arrived") {
		t.Fatalf("expected masked doc and no un-checked-in guest for finance")
	}
	finCSV := client.ActingAs(&finance).Post("/p/"+prop.Code+"/reports/police/export", url.Values{"from": {"2027-05-10"}, "to": {"2027-05-12"}, "foreign": {"1"}}).AssertOK()
	if !strings.Contains(finCSV.Body, "•••• 6655") || strings.Contains(finCSV.Body, "P88776655") || strings.Contains(finCSV.Body, "Aiman Local") {
		t.Fatalf("expected foreign-only masked CSV for finance, got: %s", finCSV.Body)
	}
	// Formula injection cells prefixed with ' and UTC timestamp converted to Asia/Kuala_Lumpur (+8).
	for _, want := range []string{"'=CMD", "'+60123456789", "'-12 Jalan Ampang", "'@evil.test", "2027-05-11 00:30"} {
		if !strings.Contains(finCSV.Body, want) {
			t.Fatalf("expected CSV to contain %q, got:\n%s", want, finCSV.Body)
		}
	}

	// Even with reports.view-documents the on-screen page stays masked; only the logged export decrypts.
	mgrPage := client.ActingAs(&manager).Get("/p/" + prop.Code + "/reports/police?from=2027-05-10&to=2027-05-12").AssertOK()
	if strings.Contains(mgrPage.Body, "P88776655") || !strings.Contains(mgrPage.Body, "•••• 6655") {
		t.Fatalf("expected masked document number on the manager's report page")
	}
	// Manager (reports.view-documents) sees decrypted passport in CSV export; audit logs NEVER store doc numbers!
	mgrCSV := client.ActingAs(&manager).Post("/p/"+prop.Code+"/reports/police/export", url.Values{"from": {"2027-05-10"}, "to": {"2027-05-12"}}).AssertOK()
	if !strings.Contains(mgrCSV.Body, "P88776655") || !strings.Contains(mgrCSV.Body, "900101-14-5566") {
		t.Fatalf("expected decrypted doc numbers for manager, got:\n%s", mgrCSV.Body)
	}
	logs, err := db.Select[models.ActivityLog](ctx, "select * from activity_logs where property_id = ? and event = 'report.exported'", prop.ID)
	if err != nil || len(logs) != 2 {
		t.Fatalf("expected 2 report.exported audit rows, got %d (err=%v)", len(logs), err)
	}
	for _, lg := range logs {
		raw, _ := json.Marshal(lg.Properties.V)
		if strings.Contains(string(raw), "P88776655") || strings.Contains(string(raw), "900101") {
			t.Fatalf("document number leaked into activity_logs: %s", string(raw))
		}
	}
}

func seedReportTaxLine(t *testing.T, client *laraveltest.Client, prop models.Property, actor models.User, stay models.Stay, tax models.Tax, amt string, revOf *int64, key string) models.FolioLine {
	t.Helper()
	ctx := client.Context()
	f, err := model.Query[models.Folio]().WhereEq("stay_id", stay.ID).First(ctx)
	if db.IsNotFound(err) {
		f = models.Folio{PropertyID: prop.ID, StayID: &stay.ID, Number: "F-" + stay.Reference, Status: models.FolioOpen}
		_ = model.Create(ctx, &f)
	}
	d := date.Date{Year: 2027, Month: 5, Day: 12}
	fl := models.FolioLine{
		FolioID: f.ID, TaxID: new(tax.ID), Kind: models.TransactionTax, Description: tax.Name,
		Quantity: 1, UnitAmount: numeric.MustParse(amt), Amount: numeric.MustParse(amt),
		PostingDate: d, ServiceDate: d, ReversalOfID: revOf, IdempotencyKey: key, UserID: new(actor.ID),
	}
	if err := model.Create(ctx, &fl); err != nil {
		t.Fatal(err)
	}
	return fl
}

func TestNonNationalGuestsAndTourismTaxReportsWithReversals(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	prop, manager, u1, u2 := fixtures.SeedUnitOwnerWorld(t, client)
	prop.CountryCode = "MY"
	prop.BusinessDate = date.Date{Year: 2027, Month: 5, Day: 20}
	_ = model.Save(ctx, &prop)

	ttx := models.Tax{PropertyID: prop.ID, Name: "Tourism Tax", Code: "TTX", RateType: models.TaxRateFlat, Rate: numeric.MustParse("10.00"), ForeignGuestsOnly: true, Enabled: true}
	sst := models.Tax{PropertyID: prop.ID, Name: "SST 8%", Code: "SST", RateType: models.TaxRatePercent, Rate: numeric.MustParse("8.00"), ForeignGuestsOnly: false, Enabled: true}
	_ = model.Create(ctx, &ttx)
	_ = model.Create(ctx, &sst)

	gBookerLocal := seedGuestWithDoc(t, client, prop, models.Guest{Name: "Local Booker", NationalityCode: new("MY")}, "", "")
	gForeignPrim := seedGuestWithDoc(t, client, prop, models.Guest{Name: "Sora Tanaka", NationalityCode: new("JP")}, models.DocPassport, "JP55443322")
	gForeign2 := seedGuestWithDoc(t, client, prop, models.Guest{Name: "Liam Reid", NationalityCode: new("AU")}, models.DocPassport, "AU99887766")
	gMissingNat := seedGuestWithDoc(t, client, prop, models.Guest{Name: "No Nationality"}, "", "")

	s1 := seedReportStay(t, client, prop, u1, gBookerLocal, date.Date{Year: 2027, Month: 5, Day: 9}, date.Date{Year: 2027, Month: 5, Day: 13}, models.StayCheckedIn, nil)
	_, _ = db.Exec(ctx, "insert into stay_guests (stay_id, guest_id, is_primary) values (?, ?, true)", s1.ID, gForeignPrim.ID)
	s2 := seedReportStay(t, client, prop, u2, gForeign2, date.Date{Year: 2027, Month: 5, Day: 11}, date.Date{Year: 2027, Month: 5, Day: 13}, models.StayCheckedOut, nil)
	seedReportStay(t, client, prop, u2, gMissingNat, date.Date{Year: 2027, Month: 5, Day: 14}, date.Date{Year: 2027, Month: 5, Day: 15}, models.StayCheckedIn, nil)

	l1 := seedReportTaxLine(t, client, prop, manager, s1, ttx, "10.00", nil, "ttx-s1-1")
	seedReportTaxLine(t, client, prop, manager, s1, ttx, "10.00", nil, "ttx-s1-2")
	seedReportTaxLine(t, client, prop, manager, s1, ttx, "-10.00", new(l1.ID), "ttx-s1-rev")
	seedReportTaxLine(t, client, prop, manager, s1, sst, "16.00", nil, "sst-s1-1")
	seedReportTaxLine(t, client, prop, manager, s2, ttx, "20.00", nil, "ttx-s2-1")

	from, to := date.Date{Year: 2027, Month: 5, Day: 10}, date.Date{Year: 2027, Month: 5, Day: 15}
	nn, err := reports.BuildNonNationalGuestsReport(ctx, &prop, from, to, true)
	if err != nil || nn.TotalStays != 2 || nn.MissingNationalityCount != 1 || nn.TotalNights != 5 || nn.TotalTourismTax != "30.00" {
		t.Fatalf("unexpected non-national summary: %+v (err=%v)", nn, err)
	}
	ttRep, err := reports.BuildTourismTaxReport(ctx, &prop, from, to, true)
	if err != nil || ttRep.TotalStays != 2 || ttRep.TotalAmount != "30.00" || len(ttRep.ByUnit) != 2 {
		t.Fatalf("unexpected tourism tax report: %+v (err=%v)", ttRep, err)
	}

	client.ActingAs(&manager).Get("/p/" + prop.Code + "/reports/non-national-guests?from=2027-05-10&to=2027-05-15").AssertOK().AssertInertia("Reports/NonNationalGuests")
	client.ActingAs(&manager).Get("/p/" + prop.Code + "/reports/tourism-tax?from=2027-05-10&to=2027-05-15").AssertOK().AssertInertia("Reports/TourismTax")
	nnCSV := client.ActingAs(&manager).Post("/p/"+prop.Code+"/reports/non-national-guests/export", url.Values{"from": {"2027-05-10"}, "to": {"2027-05-15"}}).AssertOK()
	ttCSV := client.ActingAs(&manager).Post("/p/"+prop.Code+"/reports/tourism-tax/export", url.Values{"from": {"2027-05-10"}, "to": {"2027-05-15"}}).AssertOK()
	if !strings.Contains(nnCSV.Body, "Sora Tanaka") || !strings.Contains(nnCSV.Body, "30.00") || !strings.Contains(ttCSV.Body, "Tourism Tax") || strings.Contains(ttCSV.Body, "SST 8%") {
		t.Fatalf("unexpected CSV exports:\nNN: %s\nTT: %s", nnCSV.Body, ttCSV.Body)
	}
}
