package migrations

import (
	"context"

	"go.laravel.com/db"
)

func upAddReportsPermissionsAndFolioTaxID(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table folio_lines
			add column tax_id bigint references taxes(id) on delete restrict;

		create index folio_lines_tax_id_index on folio_lines (tax_id);

		insert into role_permissions (role_id, permission)
		select id, 'reports.view' from roles where default_role in ('owner', 'manager', 'finance')
		on conflict do nothing;

		insert into role_permissions (role_id, permission)
		select id, 'reports.view-documents' from roles where default_role in ('owner', 'manager')
		on conflict do nothing;
	`)
	return err
}
