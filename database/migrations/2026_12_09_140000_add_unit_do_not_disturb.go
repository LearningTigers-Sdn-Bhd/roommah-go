package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addUnitDoNotDisturb(ctx context.Context) error {
	return schema.Alter(ctx, "units", func(table *schema.Blueprint) {
		table.Date("do_not_disturb_on").Nullable()
	})
}
