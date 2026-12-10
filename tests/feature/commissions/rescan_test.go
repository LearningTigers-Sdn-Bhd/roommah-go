package commissions_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
)

func TestOldBookingsAreRescannedOnlyAfterALedgerChange(t *testing.T) {
	b := newDirectBooking(t)
	later := time.Date(2035, 6, 16, 4, 0, 0, 0, time.UTC)
	charge := b.charge(t, "200.00", nil)
	b.record(t)
	if _, err := db.Exec(b.ctx(), "update properties set business_date = '2035-06-16', commissions_scanned_at = ? where id = ?", later.AddDate(0, 0, -1), b.property.ID); err != nil {
		t.Fatal(err)
	}
	b.client.TravelTo(later)
	post := func(amount string, reverses *int64, at time.Time) {
		b.client.Create(factories.FolioLine.For("folio", b.folio), func(line *models.FolioLine) {
			line.UnitAmount = numeric.MustParse(amount)
			line.Amount, line.ReversalOfID = line.UnitAmount, reverses
			line.SourceType, line.SourceID = new("stay_night"), &b.stay.ID
			line.PostingDate, line.ServiceDate, line.CreatedAt = b.property.BusinessDate, b.property.BusinessDate, at
		})
	}

	// A line dated before the cursor stays unseen, which proves the scan skipped the booking.
	post("-200.00", &charge.ID, later.AddDate(0, 0, -5))
	b.record(t)
	assertAmounts(t, b.entries(t), "200.00", "-20.00")

	post("60.00", nil, later)
	b.record(t)
	assertAmounts(t, b.entries(t), "200.00", "-20.00", "20.00", "-6.00")
}

func TestTheFirstRunOfAMonthRescansEveryBooking(t *testing.T) {
	b := newDirectBooking(t)
	later := time.Date(2035, 6, 16, 4, 0, 0, 0, time.UTC)
	charge := b.charge(t, "200.00", nil)
	b.record(t)
	if _, err := db.Exec(b.ctx(), "update properties set business_date = '2035-06-16', commissions_scanned_at = ? where id = ?", later.AddDate(0, -1, 0), b.property.ID); err != nil {
		t.Fatal(err)
	}
	b.client.TravelTo(later)
	b.charge(t, "-200.00", &charge.ID)
	b.record(t)
	assertAmounts(t, b.entries(t), "200.00", "-20.00", "20.00")
}
