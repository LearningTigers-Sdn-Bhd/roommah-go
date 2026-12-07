package migrations

import (
	"context"

	"go.laravel.com/db"
)

func dateTransactionCodeVersions(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table transaction_code_versions add column effective_from date;
		create unique index transaction_code_version_date on transaction_code_versions (transaction_code_id, effective_from);
	`)
	return err
}
