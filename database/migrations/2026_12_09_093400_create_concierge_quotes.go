package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createConciergeQuotes(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table concierge_quotes (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			token varchar(43) not null unique,
			ai_thread_id varchar(36) not null,
			ai_turn_id bigint references ai_turns(id),
			booking_hold_id bigint references booking_holds(id),
			unit_type_id bigint not null references unit_types(id),
			rate_plan_id bigint not null references rate_plans(id),
			arrival_date date not null,
			departure_date date not null,
			adults int not null check (adults > 0),
			quoted_total numeric(14,2) not null,
			expires_at timestamptz not null,
			foreign key (property_id, ai_thread_id) references ai_threads(property_id, id) on delete cascade,
			check (arrival_date < departure_date)
		);
		create index concierge_quotes_thread_idx on concierge_quotes (property_id, ai_thread_id, expires_at);
		create unique index concierge_quotes_hold_idx on concierge_quotes (property_id, booking_hold_id)
			where booking_hold_id is not null;
		create table concierge_quote_children (
			id bigserial primary key,
			concierge_quote_id bigint not null references concierge_quotes(id) on delete cascade,
			age int not null check (age between 0 and 17)
		);
		alter table booking_holds add column concierge_quote_id bigint references concierge_quotes(id),
			add column concierge_prior_hold_id bigint not null default 0;
	`)
	return err
}
