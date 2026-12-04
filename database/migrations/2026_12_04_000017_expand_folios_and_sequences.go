package migrations

import (
	"context"

	"go.laravel.com/db"
)

func expandFoliosAndSequences(ctx context.Context) error {
	if _, err := db.Exec(ctx, `
		create table document_sequences (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			doc_type varchar(32) not null,
			last_number bigint not null default 0,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (property_id, doc_type)
		)
	`); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		alter table folios
			add column invoice_number varchar(32),
			add column voided_at timestamptz,
			add column voided_by bigint references users(id) on delete set null,
			add column void_reason varchar(500)
	`); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		create unique index folios_property_invoice_number_uidx
			on folios (property_id, invoice_number)
			where invoice_number is not null
	`); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `
		alter table folio_lines
			add column charge_item_id bigint references charge_items(id) on delete set null
	`)
	return err
}
