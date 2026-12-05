package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addOnboardingStart(ctx context.Context) error {
	if _, err := db.Exec(ctx, "alter table properties add column onboarding_started_at timestamptz"); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `update properties set onboarding_started_at = created_at
		where status in ('onboarding', 'pending_approval', 'rejected')
			or suspended_from_status in ('onboarding', 'pending_approval', 'rejected')`)
	return err
}
