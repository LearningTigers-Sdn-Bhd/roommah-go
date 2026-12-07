package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addSignInSessionTimes(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table sign_in_events add column last_active_at timestamptz, add column signed_out_at timestamptz;
		create index sign_in_events_open_sessions on sign_in_events(user_id, last_active_at desc) where result = 'succeeded' and signed_out_at is null;
	`)
	return err
}
