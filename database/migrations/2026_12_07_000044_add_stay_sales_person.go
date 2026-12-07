package migrations

import (
	"context"
	"go.laravel.com/db"
)

func addStaySalesPerson(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table stays add column sales_person_id bigint references users(id) on delete set null;
		create index stays_sales_person on stays (property_id, sales_person_id) where sales_person_id is not null;
	`)
	return err
}
