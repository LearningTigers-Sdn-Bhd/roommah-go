package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createGoLiveReviews(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table properties add column went_live_at timestamptz;
		create table go_live_reviews (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			submitted_by bigint not null references users(id),
			submitted_at timestamptz not null,
			decision varchar(16) check (decision in ('approved', 'rejected', 'withdrawn')),
			reason text,
			decided_by bigint references users(id),
			decided_at timestamptz,
			opening_date date,
			check ((decision is null) = (decided_at is null)),
			check ((decision is null) = (decided_by is null)),
			check (decision is distinct from 'approved' or opening_date is not null),
			check (decision is distinct from 'rejected' or nullif(trim(reason), '') is not null)
		);
		create unique index go_live_reviews_pending_uidx on go_live_reviews(property_id) where decision is null;
		create index go_live_reviews_history_idx on go_live_reviews(property_id, id desc);
	`)
	return err
}
