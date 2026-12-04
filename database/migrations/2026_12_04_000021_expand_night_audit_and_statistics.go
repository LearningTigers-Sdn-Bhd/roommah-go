package migrations

import (
	"context"

	"go.laravel.com/db"
)

func expandNightAuditAndStatistics(ctx context.Context) error {
	stmts := []string{
		`alter table property_settings
			add column missed_arrival_policy varchar(32) not null default 'keep_as_late_arrival'
				check (missed_arrival_policy in ('mark_no_show', 'keep_as_late_arrival')),
			add column overdue_departure_policy varchar(32) not null default 'block'
				check (overdue_departure_policy in ('extend_one_night', 'block'))`,
		`alter table stays
			add column late_arrival_expected boolean not null default false`,
		`create table daily_statistics (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			business_date date not null,
			units_available int not null default 0,
			units_sold int not null default 0,
			occupancy numeric(7,4) not null default 0 check (occupancy >= 0),
			adr numeric(12,2) not null default 0,
			revpar numeric(12,2) not null default 0,
			room_revenue numeric(12,2) not null default 0,
			arrivals int not null default 0,
			departures int not null default 0,
			no_shows int not null default 0,
			in_house_guests int not null default 0,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (property_id, business_date)
		)`,
		`create table daily_revenue (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			business_date date not null,
			code_key varchar(40) not null,
			transaction_code_id bigint references transaction_codes(id) on delete set null,
			amount numeric(12,2) not null default 0,
			line_count int not null default 0,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (property_id, business_date, code_key)
		)`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
