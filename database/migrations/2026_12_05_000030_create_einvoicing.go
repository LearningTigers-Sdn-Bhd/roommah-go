package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func createEInvoicing(ctx context.Context) error {
	if _, err := db.Unprepared(ctx, einvoiceTables); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `
        insert into role_permissions (role_id, permission)
        select r.id, p.permission
        from roles r cross join (values (?::text), (?::text)) p(permission)
        where r.default_role in (?, ?, ?)
        on conflict (role_id, permission) do nothing
    `, models.PermEInvoiceView, models.PermEInvoiceManage, models.RoleOwner, models.RoleManager, models.RoleFinance)
	return err
}

const einvoiceTables = `
    alter table guests add column tax_number_encrypted text;
    alter table guests add column billing_postcode text;
    alter table guests add column billing_state text;
    create table e_invoice_settings (
        id bigint generated always as identity primary key,
        property_id bigint not null unique references properties (id),
        enabled boolean not null default false,
        send_on_close boolean not null default false,
        consolidate boolean not null default false,
        enabled_at timestamptz,
        sandbox boolean not null default true,
        client_id_encrypted text not null default '',
        secret_encrypted text not null default '',
        certificate_encrypted text not null default '',
        signing_key_encrypted text not null default '',
        supplier_name text not null default '',
        supplier_tin text not null default '',
        supplier_brn text not null default '',
        supplier_street text not null default '',
        supplier_city text not null default '',
        supplier_postcode text not null default '',
        supplier_state text not null default '',
        supplier_email text not null default '',
        supplier_phone text not null default '',
        msic text not null default '',
        business_description text not null default '',
        sst_number text not null default '',
        tourism_tax_number text not null default '',
        last_tested_at timestamptz
    );
    create table e_invoice_submissions (
        id bigint generated always as identity primary key,
        property_id bigint not null references properties (id),
        folio_id bigint references folios (id),
        original_id bigint,
        month date,
        number text not null,
        kind text not null check (kind in ('invoice','credit_note','refund_note','monthly')),
        status text not null check (status in ('preparing','submitted','valid','rejected','cancelled')),
        total numeric(16,2) not null check (total > 0),
        sandbox boolean not null,
        buyer_name text not null,
        snapshot_encrypted text not null,
        idempotency_key text not null,
        submission_uid text,
        uuid text,
        long_id text,
        sent_at timestamptz,
        validated_at timestamptz,
        cancelled_at timestamptz,
        cancel_key text,
        cancel_reason text,
        cancel_actor_id bigint references users (id),
        cancel_failed boolean not null default false,
        status_message text,
        created_by bigint references users (id),
        created_at timestamptz not null default now(),
        unique (property_id, id),
        unique (property_id, idempotency_key),
        unique (property_id, cancel_key),
        foreign key (property_id, original_id) references e_invoice_submissions (property_id, id),
        check ((kind = 'invoice') = (folio_id is not null)),
        check ((kind = 'monthly') = (month is not null)),
        check ((kind in ('credit_note','refund_note')) = (original_id is not null))
    );
    create unique index one_active_einvoice_per_folio on e_invoice_submissions (property_id, folio_id)
        where folio_id is not null and status in ('preparing','submitted','valid');
    create index einvoice_recovery on e_invoice_submissions (property_id, status, created_at)
        where status in ('preparing','submitted') or (cancel_key is not null and status = 'valid' and not cancel_failed);
    create index einvoice_original_notes on e_invoice_submissions (property_id, original_id);
    create index einvoice_month ON e_invoice_submissions (property_id, month) where month is not null;
    create table e_invoice_submission_folios (
        property_id bigint not null references properties (id),
        submission_id bigint not null,
        folio_id bigint not null references folios (id),
        line_number integer not null check (line_number > 0),
        primary key (property_id, submission_id, folio_id),
        unique (property_id, submission_id, line_number),
        foreign key (property_id, submission_id) references e_invoice_submissions (property_id, id)
    );
    create index einvoice_membership on e_invoice_submission_folios (property_id, folio_id);
`
