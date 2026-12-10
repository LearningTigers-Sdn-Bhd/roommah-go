package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addCommissionCursor(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table properties add column commissions_scanned_at timestamptz;
		create index folio_lines_created_idx on folio_lines (created_at);
	`)
	return err
}
