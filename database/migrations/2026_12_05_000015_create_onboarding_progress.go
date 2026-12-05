package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createOnboardingProgress(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table properties
			add column onboarding_last_activity_at timestamptz,
			add column onboarding_reminder_stage smallint not null default 0
				check (onboarding_reminder_stage between 0 and 2);

		create table property_onboarding_steps (
			property_id bigint not null references properties(id) on delete cascade,
			step varchar(24) not null check (step in ('basics', 'unit-types', 'units', 'rates', 'taxes',
				'payment-methods', 'check-in', 'house-rules', 'door-locks', 'channels')),
			skipped boolean not null check (not skipped or step in ('door-locks', 'channels')),
			primary key (property_id, step)
		);

		insert into role_permissions (role_id, permission)
		select id, 'onboarding.manage' from roles where default_role = 'owner'
		on conflict (role_id, permission) do nothing;
	`)
	return err
}
