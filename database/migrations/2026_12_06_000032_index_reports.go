package migrations

import (
	"context"

	"go.laravel.com/db"
)

func indexReports(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create index stays_report_departures on stays (property_id, departure_date, id);
		create index stays_report_booked on stays (property_id, created_at, id);
		create index folios_report_stays on folios (property_id, stay_id, id);
		create index folio_lines_report_dates on folio_lines (folio_id, posting_date, id);
		create index payments_report_dates on payments (property_id, received_on, id);
	`)
	return err
}
