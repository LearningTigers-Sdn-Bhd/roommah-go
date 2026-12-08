package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createFolioManualBatches(ctx context.Context) error {
	if _, err := db.Exec(ctx, `
		create table folio_manual_batches (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			folio_id bigint not null references folios(id) on delete cascade,
			reason text not null,
			idempotency_key text not null unique,
			user_id bigint references users(id) on delete set null,
			created_at timestamptz not null default now()
		)
	`); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `create index folio_manual_batches_property_folio_idx on folio_manual_batches (property_id, folio_id)`); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `alter table folio_lines add column manual_batch_id bigint references folio_manual_batches(id) on delete restrict`); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `create index folio_lines_manual_batch_idx on folio_lines (manual_batch_id) where manual_batch_id is not null`); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `update folio_lines set service_date = posting_date where service_date > posting_date`); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `alter table folio_lines add constraint folio_lines_service_before_posting check (service_date <= posting_date)`)
	return err
}
