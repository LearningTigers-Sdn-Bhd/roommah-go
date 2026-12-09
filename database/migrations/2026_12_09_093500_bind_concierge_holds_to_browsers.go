package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func bindConciergeHoldsToBrowsers(ctx context.Context) error {
	return schema.Alter(ctx, "booking_holds", func(table *schema.Blueprint) {
		table.String("checkout_secret_digest").Length(64).Nullable()
	})
}
