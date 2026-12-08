package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createPackagePricingTables(ctx context.Context) error {
	if err := alterRatePlansForPackages(ctx); err != nil {
		return err
	}
	return createPackagePriceTables(ctx)
}

func alterRatePlansForPackages(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table rate_plans
			drop constraint rate_plans_pricing_basis_check,
			add column fixed_nights integer,
			add column package_unit varchar(16),
			add column extra_night_rate_plan_id bigint,
			add column drop_out_pricing varchar(16),
			add constraint rate_plans_extra_night_fk foreign key (property_id, extra_night_rate_plan_id)
				references rate_plans(property_id, id) on delete restrict,
			add constraint rate_plans_pricing_basis_check check (
				(pricing_basis in ('per_unit', 'per_guest', 'per_bed')
					and day_use_min_hours is null and day_use_max_hours is null
					and day_use_from is null and day_use_until is null
					and fixed_nights is null and package_unit is null
					and extra_night_rate_plan_id is null and drop_out_pricing is null)
				or (pricing_basis = 'day_use' and not bookable_online and parent_rate_plan_id is null
					and day_use_min_hours is not null and day_use_max_hours is not null
					and day_use_min_hours between 1 and day_use_max_hours and day_use_max_hours <= 23
					and ((day_use_from is null and day_use_until is null)
						or (day_use_from is not null and day_use_until is not null
							and day_use_from >= 0 and day_use_until < 1440
							and day_use_until - day_use_from >= day_use_min_hours * 60))
					and fixed_nights is null and package_unit is null
					and extra_night_rate_plan_id is null and drop_out_pricing is null)
				or (pricing_basis = 'package'
					and day_use_min_hours is null and day_use_max_hours is null
					and day_use_from is null and day_use_until is null
					and fixed_nights is not null and fixed_nights between 0 and 30
					and package_unit is not null and package_unit in ('per_guest', 'per_unit')
					and (fixed_nights > 0 or (not bookable_online and extra_night_rate_plan_id is null))
					and (drop_out_pricing is null or drop_out_pricing in ('keep_price', 'reprice'))
					and (parent_rate_plan_id is null or derivation = 'percent'))
			);
	`)
	return err
}

func createPackagePriceTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table package_prices (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			rate_plan_id bigint not null references rate_plans(id) on delete cascade,
			unit_type_id bigint references unit_types(id) on delete cascade,
			arrival_from date not null,
			arrival_to date not null,
			min_pax integer check (min_pax is null or min_pax between 1 and 99),
			max_pax integer check (max_pax is null or max_pax between 1 and 99),
			amount numeric(12,2) not null check (amount >= 0),
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			check (arrival_to >= arrival_from),
			check (min_pax is null or max_pax is null or min_pax <= max_pax)
		);
		create index package_prices_lookup_idx on package_prices (rate_plan_id, unit_type_id, arrival_from, arrival_to);

		create table package_price_child_amounts (
			id bigserial primary key,
			package_price_id bigint not null references package_prices(id) on delete cascade,
			age_group_id bigint not null references property_age_groups(id) on delete cascade,
			amount numeric(12,2) not null check (amount >= 0),
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (package_price_id, age_group_id)
		);

		create table rate_plan_arrival_weekdays (
			id bigserial primary key,
			rate_plan_id bigint not null references rate_plans(id) on delete cascade,
			weekday varchar(12) not null check (weekday in ('monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday', 'sunday')),
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (rate_plan_id, weekday)
		);
	`)
	return err
}
