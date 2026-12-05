package migrations

import (
	"context"

	"go.laravel.com/db"
)

func allowRejectedProperties(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table properties drop constraint properties_status_check;
		alter table properties add constraint properties_status_check
			check (status in ('onboarding', 'pending_approval', 'rejected', 'live', 'suspended'));
	`)
	return err
}
