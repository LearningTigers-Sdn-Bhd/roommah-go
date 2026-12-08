package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createPackageActivitiesAndCrossProperty(ctx context.Context) error {
	if err := createPackageActivityTables(ctx); err != nil {
		return err
	}
	return createCrossPropertyPackageTables(ctx)
}

func createPackageActivityTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table rate_plan_activities (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			rate_plan_id bigint not null references rate_plans(id) on delete cascade,
			charge_item_id bigint not null references charge_items(id) on delete restrict,
			name varchar(120) not null check (name = btrim(name) and name <> ''),
			starts_at varchar(5) check (starts_at is null or starts_at ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
			ends_at varchar(5) check (ends_at is null or ends_at ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
			day_offset integer not null default 0 check (day_offset between 0 and 60),
			is_default_selected boolean not null default true,
			active boolean not null default true,
			position integer not null default 0 check (position >= 0),
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			check ((starts_at is null and ends_at is null) or (starts_at is not null and ends_at is not null and ends_at > starts_at))
		);
		create index rate_plan_activities_plan_order_idx on rate_plan_activities (rate_plan_id, position, id);

		create table stay_package_activities (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			stay_id bigint not null references stays(id) on delete cascade,
			rate_plan_activity_id bigint not null references rate_plan_activities(id) on delete restrict,
			charge_item_id bigint not null references charge_items(id) on delete restrict,
			name varchar(120) not null check (name = btrim(name) and name <> ''),
			activity_date date not null,
			starts_at varchar(5) check (starts_at is null or starts_at ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
			ends_at varchar(5) check (ends_at is null or ends_at ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
			quantity integer not null default 1 check (quantity >= 1),
			included_in_package boolean not null default true check (included_in_package = true),
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			check ((starts_at is null and ends_at is null) or (starts_at is not null and ends_at is not null and ends_at > starts_at))
		);
		create index stay_package_activities_stay_idx on stay_package_activities (property_id, stay_id, activity_date);
	`)
	return err
}

func createCrossPropertyPackageTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table rate_plan_package_legs (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			rate_plan_id bigint not null references rate_plans(id) on delete cascade,
			leg_order integer not null check (leg_order >= 1),
			leg_property_id bigint references properties(id) on delete restrict,
			partner_rate_plan_id bigint references rate_plans(id) on delete restrict,
			default_nights integer not null check (default_nights between 1 and 30),
			third_party_name varchar(200),
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (rate_plan_id, leg_order),
			check (
				(leg_property_id is null and partner_rate_plan_id is null and third_party_name is not null and btrim(third_party_name) <> '')
				or (leg_property_id is not null and third_party_name is null and (
					(leg_property_id = property_id and partner_rate_plan_id is null)
					or (leg_property_id <> property_id and partner_rate_plan_id is not null)
				))
			)
		);

		create table package_stays (
			id bigserial primary key,
			package_group_id varchar(36) not null,
			selling_stay_id bigint not null references stays(id) on delete cascade,
			selling_property_id bigint not null references properties(id) on delete cascade,
			stay_id bigint not null unique references stays(id) on delete cascade,
			property_id bigint not null references properties(id) on delete cascade,
			role varchar(16) not null check (role in ('seller', 'partner')),
			leg_order integer not null check (leg_order >= 1),
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		);
		create index package_stays_group_idx on package_stays (package_group_id, leg_order);
		create index package_stays_selling_idx on package_stays (selling_stay_id);

		create table package_external_legs (
			id bigserial primary key,
			property_id bigint not null references properties(id) on delete cascade,
			selling_stay_id bigint not null references stays(id) on delete cascade,
			leg_order integer not null check (leg_order >= 1),
			hotel_name varchar(200) not null check (btrim(hotel_name) <> ''),
			arrival_date date not null,
			departure_date date not null,
			confirmation_number varchar(100),
			notes text,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			check (departure_date > arrival_date)
		);
		create index package_external_legs_selling_idx on package_external_legs (selling_stay_id, leg_order);
	`)
	return err
}
