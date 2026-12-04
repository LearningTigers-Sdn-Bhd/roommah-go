package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createCleaningTasksTable(ctx context.Context) error {
	stmts := []string{
		`create table cleaning_tasks (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			unit_id bigint not null references units(id) on delete cascade,
			stay_id bigint references stays(id) on delete set null,
			scheduled_date date not null,
			trigger_source varchar(24) not null check (trigger_source in ('departure', 'night_audit', 'manual')),
			status varchar(24) not null default 'pending' check (status in ('pending', 'in_progress', 'clean', 'inspected')),
			is_priority boolean not null default false,
			assigned_to bigint references users(id) on delete set null,
			started_at timestamptz,
			finished_at timestamptz,
			inspected_at timestamptz,
			inspected_by bigint references users(id) on delete set null,
			remark varchar(500),
			needs_maintenance boolean not null default false,
			idempotency_key varchar(120),
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)`,
		`create index cleaning_tasks_property_schedule_idx on cleaning_tasks (property_id, scheduled_date, status)`,
		`create index cleaning_tasks_property_assignee_idx on cleaning_tasks (property_id, assigned_to)`,
		`create unique index cleaning_tasks_property_idempotency_unique
			on cleaning_tasks (property_id, idempotency_key)
			where idempotency_key is not null`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
