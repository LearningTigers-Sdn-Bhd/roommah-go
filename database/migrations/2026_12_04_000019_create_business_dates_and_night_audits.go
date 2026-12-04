package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createBusinessDatesAndNightAudits(ctx context.Context) error {
	if err := createBusinessDatesTable(ctx); err != nil {
		return err
	}
	if err := createNightAuditsTable(ctx); err != nil {
		return err
	}
	if err := createNightAuditStepsTable(ctx); err != nil {
		return err
	}
	return createNightAuditExceptionsTable(ctx)
}

func createBusinessDatesTable(ctx context.Context) error {
	stmts := []string{
		`create table business_dates (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			date date not null,
			status varchar(20) not null default 'open' check (status in ('open', 'auditing', 'closed')),
			opened_at timestamptz not null default now(),
			closed_at timestamptz,
			closed_by bigint references users(id) on delete set null,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (property_id, date)
		)`,
		`create unique index business_dates_one_current_uidx
			on business_dates (property_id) where status in ('open', 'auditing')`,
		`insert into business_dates (property_id, date, status, opened_at, created_at, updated_at)
			select id, business_date, 'open', now(), now(), now()
			from properties
			on conflict (property_id, date) do nothing`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func createNightAuditsTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table night_audits (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			business_date_id bigint not null unique references business_dates(id) on delete restrict,
			trigger varchar(20) not null default 'manual' check (trigger in ('scheduled', 'manual')),
			status varchar(20) not null default 'running' check (status in ('running', 'completed', 'failed')),
			started_at timestamptz not null default now(),
			completed_at timestamptz,
			run_by bigint references users(id) on delete set null,
			forced boolean not null default false,
			force_reason varchar(500),
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			check (not forced or (force_reason is not null and length(trim(force_reason)) > 0))
		)
	`)
	return err
}

func createNightAuditStepsTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table night_audit_steps (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			night_audit_id bigint not null references night_audits(id) on delete cascade,
			step varchar(40) not null,
			status varchar(20) not null default 'running' check (status in ('running', 'completed', 'failed')),
			processed_count int not null default 0,
			failed_count int not null default 0,
			started_at timestamptz not null default now(),
			finished_at timestamptz,
			error_message varchar(500),
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (night_audit_id, step)
		)
	`)
	return err
}

func createNightAuditExceptionsTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table night_audit_exceptions (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			night_audit_id bigint not null references night_audits(id) on delete cascade,
			step varchar(40) not null,
			stay_id bigint references stays(id) on delete set null,
			type varchar(40) not null,
			message varchar(500) not null,
			resolved_at timestamptz,
			resolved_by bigint references users(id) on delete set null,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)
	`)
	return err
}
