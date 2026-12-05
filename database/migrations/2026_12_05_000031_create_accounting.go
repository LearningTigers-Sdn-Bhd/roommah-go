package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func createAccounting(ctx context.Context) error {
	if _, err := db.Unprepared(ctx, accountingTables); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `
        insert into role_permissions (role_id, permission)
        select id, ? from roles where default_role in (?, ?)
        on conflict (role_id, permission) do nothing
    `, models.PermAccountingManage, models.RoleOwner, models.RoleManager)
	return err
}

const accountingTables = `
    insert into transaction_codes (property_id, system_key, code, name, kind, category, is_system)
    select p.id, 'online_payment', case when exists (
        select 1 from transaction_codes t where t.property_id = p.id and t.code = 'RM-ONLINE'
    ) then 'RM-ONLINE-' || p.id else 'RM-ONLINE' end, 'Online payments', 'payment', 'card', true
    from properties p on conflict do nothing;
    create table accounting_connections (
        id bigint generated always as identity primary key,
        property_id bigint not null unique references properties (id),
        token_encrypted text not null default '',
        subdomain_encrypted text not null default '',
        sandbox boolean not null default true,
        guest_account_code text not null default '',
        enabled boolean not null default false,
        enabled_at timestamptz,
        last_error text,
        last_tested_at timestamptz,
        updated_at timestamptz not null default now()
    );
    create table accounting_syncs (
        id bigint generated always as identity primary key,
        property_id bigint not null references properties (id),
        business_date_id bigint not null references business_dates (id),
        idempotency_key text not null,
        status text not null check (status in ('pending','pushed','failed','skipped')),
        company_digest text,
        external_id text,
        last_error text,
        attempts integer not null default 0,
        sent_at timestamptz,
        pushed_at timestamptz,
        failure_notified_at timestamptz,
        created_at timestamptz not null default now(),
        updated_at timestamptz not null default now(),
        unique (property_id, business_date_id),
        unique (property_id, idempotency_key)
    );
    create index accounting_sync_history on accounting_syncs (property_id, id desc);
`
