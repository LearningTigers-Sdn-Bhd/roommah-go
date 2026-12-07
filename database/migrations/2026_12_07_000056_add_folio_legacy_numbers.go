package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addFolioLegacyNumbers(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `alter table folios add column legacy_number varchar(40)`)
	return err
}
