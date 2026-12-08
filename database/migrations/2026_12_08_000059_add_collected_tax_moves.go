package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addCollectedTaxMoves(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table companies add column pays_collected_taxes boolean not null default false;
		alter table stay_groups add column collected_taxes_payer varchar(16) check (collected_taxes_payer in ('guest', 'company'));
		alter table folio_lines add column transfer_group_id varchar(64);
		create index folio_lines_transfer_group_idx on folio_lines (transfer_group_id) where transfer_group_id is not null;
	`)
	return err
}
