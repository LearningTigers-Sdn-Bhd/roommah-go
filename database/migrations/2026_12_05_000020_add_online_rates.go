package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addOnlineRates(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table rate_plans add column bookable_online boolean not null default false")
	return err
}
