package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createCleaningLayouts(ctx context.Context) error {
	_, err := db.Exec(ctx, `create table cleaning_layouts (
		property_id bigint primary key references properties(id) on delete cascade,
		columns text[] not null,
		landscape boolean not null
	)`)
	return err
}
