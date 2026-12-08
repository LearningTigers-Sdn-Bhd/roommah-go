package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addDayUse(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table stays drop constraint stays_dates_check,
			add column stay_type varchar(20) not null default 'overnight',
			add column day_use_start integer,
			add column day_use_end integer,
			add column day_use_vacated integer,
			add column day_use_amount numeric(12,2),
			add column day_use_override boolean not null default false,
			add constraint stays_dates_check check (
				(stay_type = 'overnight' and departure_date > arrival_date
					and day_use_start is null and day_use_end is null and day_use_amount is null
					and day_use_vacated is null and not day_use_override)
				or (stay_type = 'day_use' and departure_date = arrival_date and unit_id is not null
					and day_use_start is not null and day_use_end is not null
					and day_use_start >= 0 and day_use_end < 1440 and day_use_end > day_use_start
					and (day_use_end - day_use_start) % 60 = 0
					and day_use_amount is not null and day_use_amount >= 0
					and (day_use_vacated is null or day_use_vacated >= day_use_start and day_use_vacated < day_use_end))
			);
		-- A singleton unit range gives GiST unit equality without an extension.
		alter table stays add constraint stays_day_use_overlap exclude using gist (
			int8range(unit_id, unit_id, '[]') with &&,
			tsrange(arrival_date + make_interval(mins => day_use_start),
				arrival_date + make_interval(mins => coalesce(day_use_vacated, day_use_end))) with &&
		) where (stay_type = 'day_use' and status in ('confirmed', 'checked_in', 'checked_out'));
		create index stays_day_use_unit_day on stays(property_id, unit_id, arrival_date)
			where stay_type = 'day_use' and status in ('confirmed', 'checked_in', 'checked_out');
		alter table rate_plans drop constraint rate_plans_pricing_basis_check,
			add column day_use_min_hours int,
			add column day_use_max_hours int,
			add column day_use_from int,
			add column day_use_until int,
			add constraint rate_plans_pricing_basis_check check (
				(pricing_basis in ('per_unit', 'per_guest') and day_use_min_hours is null and day_use_max_hours is null
					and day_use_from is null and day_use_until is null)
				or (pricing_basis = 'day_use' and not bookable_online and parent_rate_plan_id is null
					and day_use_min_hours is not null and day_use_max_hours is not null
					and day_use_min_hours between 1 and day_use_max_hours and day_use_max_hours <= 23
					and ((day_use_from is null and day_use_until is null)
						or (day_use_from is not null and day_use_until is not null
							and day_use_from >= 0 and day_use_until < 1440
							and day_use_until - day_use_from >= day_use_min_hours * 60)))
			);
		alter table daily_statistics add column day_use_sold integer not null default 0,
			add column day_use_revenue numeric(15,2) not null default 0;
		create table rate_hour_prices (
			id bigserial primary key,
			daily_rate_id bigint not null references daily_rates(id) on delete cascade,
			hours integer not null check (hours between 1 and 23),
			amount numeric(12,2) not null check (amount >= 0),
			unique (daily_rate_id, hours)
		);
		insert into transaction_codes (property_id, system_key, code, name, kind, category, is_system, active, created_at, updated_at)
		select p.id, 'day_use_revenue', 'DAY_USE', 'Day use', 'charge', 'unit', true, true, now(), now()
		from properties p;
		insert into tax_transaction_codes (tax_id, transaction_code_id)
		select t.id, d.id from transaction_codes d
		join transaction_codes n on n.property_id = d.property_id and n.system_key = 'unit_revenue'
		join tax_transaction_codes l on l.transaction_code_id = n.id
		join taxes t on t.id = l.tax_id and t.property_id = d.property_id and t.rate_type = 'percent'
		where d.system_key = 'day_use_revenue';
	`)
	return err
}
