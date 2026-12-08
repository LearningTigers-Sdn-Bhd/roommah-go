package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createRatePlanInclusions(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table rate_plan_inclusions (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			rate_plan_id bigint not null references rate_plans(id) on delete cascade,
			charge_item_id bigint not null references charge_items(id) on delete restrict,
			meal_period_id bigint references meal_periods(id) on delete restrict,
			charging_unit varchar(20) not null check (charging_unit in ('per_item', 'per_stay', 'per_night', 'per_guest', 'per_guest_night')),
			quantity integer not null default 1 check (quantity >= 1),
			allocated_amount numeric(12,2) not null check (allocated_amount >= 0),
			starts_on varchar(30) not null default 'arrival_day' check (starts_on in ('arrival_day', 'day_after_arrival')),
			ends_on varchar(30) not null default 'departure_day' check (ends_on in ('departure_day', 'night_before_departure')),
			position integer not null default 0 check (position >= 0),
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		);
		create index rate_plan_inclusions_plan_order_idx on rate_plan_inclusions (rate_plan_id, position, id);
		create index rate_plan_inclusions_meal_period_idx on rate_plan_inclusions (property_id, meal_period_id)
			where meal_period_id is not null;
	`)
	return err
}
