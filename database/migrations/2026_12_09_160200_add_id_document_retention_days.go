package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addIDDocumentRetentionDays(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table property_settings
			add column if not exists id_document_retention_days integer
				check (id_document_retention_days is null or (id_document_retention_days >= 1 and id_document_retention_days <= 3650));
	`)
	return err
}
