package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addConciergeWalkIn(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		alter table property_concierge_settings add column walk_in_enabled boolean not null default false;
		alter table stays add column concierge_walk_in_key char(64);
		create unique index stays_concierge_walk_in_key on stays(property_id, concierge_walk_in_key)
			where concierge_walk_in_key is not null;
	`)
	return err
}
