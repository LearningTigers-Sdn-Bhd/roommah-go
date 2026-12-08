package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addFolioLineMigrated(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table folio_lines add column migrated boolean not null default false;
		create index folio_lines_migrated_idx on folio_lines (folio_id) where migrated = true;
	`)
	return err
}
