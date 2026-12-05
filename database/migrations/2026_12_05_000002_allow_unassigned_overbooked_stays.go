package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func allowUnassignedOverbookedStays(ctx context.Context) error {
	if _, err := db.Exec(ctx, "alter table stays alter column unit_id drop not null"); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "alter table stay_nights alter column unit_id drop not null"); err != nil {
		return err
	}
	return schema.Alter(ctx, "stays", func(table *schema.Blueprint) {
		table.Boolean("overbooked").Default(false)
	})
}
