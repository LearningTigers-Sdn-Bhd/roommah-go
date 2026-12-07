package ledger_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

const ezeeArrivalHeader = "Res. No,Guest,Room,Rate(RM),Arrival,Departure,Nights,Pax,Res.Type,Company,Deposit(RM),Business Source,Reservation Remarks\n"

func TestArrivalImportPreviewAndReplay(t *testing.T) {
	client, f, base := arrivalImportFixture(t)
	file := arrivalImportFile(
		"RES100, Mr.JANE TAN,A-101 - Deluxe Room (King),150.00,12/10/2026 03:00:00 PM,16/10/2026 12:00:00 PM,4,2 / 0,Confirm Booking,,200.00,,\n" +
			"RES200-1,Ms.LIM MEI,A-102 - Deluxe Room (King),180.00,20/10/2026,22/10/2026,2,2 / 0,Confirm Booking,,100.00,,\n" +
			"RES200-2,Mr.ONG KAH, - Deluxe Room (King),180.00,20/10/2026,22/10/2026,2,2 / 0,Confirm Booking,,,,\n" +
			"RES300,Mr.GONE,A-102 - Deluxe Room (King),180.00,24/10/2026,25/10/2026,1,2 / 0,Released,,,,\n",
	)
	client.Upload(base+"/preview", nil, file).AssertOK().AssertJSONCount("rows", 4).
		AssertJSONPath("rows.0.guest", "JANE TAN").AssertJSONPath("rows.0.outcome", "past_in_house").
		AssertJSONPath("rows.0.total", "600.00").AssertJSONPath("rows.0.deposit", "200.00").
		AssertJSONPath("rows.0.arrival_time", "15:00").AssertJSONPath("rows.1.group", "RES200").
		AssertJSONPath("rows.1.total", "360.00").AssertJSONPath("rows.2.unit", "").
		AssertJSONPath("rows.3.outcome", "skipped")
	client.AssertDatabaseMissing("stay_groups", db.Values{"property_id": f.Prop.ID})
	client.Upload(base, url.Values{"reason": {"Imported from eZee"}}, file).AssertRedirect("/p/" + f.Prop.Code + "/stays")
	client.AssertDatabaseCount("stay_groups", 2)
	client.AssertDatabaseCount("stays", 3)
	client.AssertDatabaseHas("stay_nights", db.Values{"unit_id": f.UnitA.ID, "amount": "150.00"})
	client.AssertDatabaseHas("stay_nights", db.Values{"unit_id": f.UnitB.ID, "amount": "180.00"})
	client.AssertDatabaseHas("stays", db.Values{"property_id": f.Prop.ID, "unit_id": nil, "overbooked": false})
	client.AssertDatabaseHas("folio_lines", db.Values{"source_type": "stay_night", "service_date": "2026-10-12", "posting_date": "2026-10-14"})
	client.AssertDatabaseHas("payments", db.Values{"property_id": f.Prop.ID, "method": models.PaymentOldSystem, "reference": "RES100", "amount": "200.00", "receipt_number": nil})
	client.AssertDatabaseHas("payments", db.Values{"property_id": f.Prop.ID, "method": models.PaymentOldSystem, "reference": "RES200-1", "amount": "100.00", "receipt_number": nil})
	client.Upload(base+"/preview", nil, file).AssertOK().AssertJSONPath("rows.0.outcome", "already_imported")
	client.Upload(base, url.Values{"reason": {"Replay"}}, file).AssertInvalid("file")
	client.AssertDatabaseCount("stay_groups", 2)
	client.AssertDatabaseCount("payments", 2)
}

func TestArrivalImportRefusalRollsBackBatch(t *testing.T) {
	client, f, base := arrivalImportFixture(t)
	first := "RES500,Ms.FIRST,A-101 - Deluxe Room (King),100.00,20/10/2026,21/10/2026,1,2 / 0,Confirm Booking,,,,\n"
	unknown := first + "RES501,Ms.LOST,A-999 - Deluxe Room (King),100.00,20/10/2026,21/10/2026,1,2 / 0,Confirm Booking,,,,\n"
	client.Upload(base+"/preview", nil, arrivalImportFile(unknown)).AssertOK().AssertJSONPath("rows.1.problems.0", "Unknown unit A-999.")
	client.Upload(base, url.Values{"reason": {"Import"}}, arrivalImportFile(unknown)).AssertInvalid("file")
	full := first +
		"RES501,Ms.SECOND,A-102 - Deluxe Room (King),100.00,20/10/2026,21/10/2026,1,2 / 0,Confirm Booking,,,,\n" +
		"RES502,Ms.THIRD, - Deluxe Room (King),100.00,20/10/2026,21/10/2026,1,2 / 0,Confirm Booking,,,,\n"
	client.Upload(base, url.Values{"reason": {"Import"}}, arrivalImportFile(full)).AssertInvalid("file")
	client.AssertDatabaseMissing("stay_groups", db.Values{"property_id": f.Prop.ID})
	client.AssertDatabaseMissing("stays", db.Values{"property_id": f.Prop.ID})
}

func arrivalImportFixture(t *testing.T) (*laraveltest.Client, fixtures.StayFixture, string) {
	t.Helper()
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	f.UnitType.Name = "Deluxe King"
	f.Prop.BusinessDate = f.Prop.BusinessDate.AddDays(2)
	if err := model.Save(client.Context(), &f.UnitType); err != nil {
		t.Fatal(err)
	}
	if err := model.Save(client.Context(), &f.Prop); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), `insert into business_dates(property_id, date, status, opened_at, closed_at)
		values (?, '2026-10-10', 'closed', now(), now())`, f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	return client.ActingAs(&f.User), f, "/p/" + f.Prop.Code + "/stays/import"
}

func arrivalImportFile(rows string) webtest.File {
	return webtest.File{Field: "file", Name: "arrivals.csv", Content: []byte(ezeeArrivalHeader + rows)}
}
