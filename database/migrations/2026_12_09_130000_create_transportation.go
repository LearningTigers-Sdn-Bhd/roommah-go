package migrations

import (
	"context"

	"go.laravel.com/db"
)

const transportClock = `~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'`

func createTransportation(ctx context.Context) error {
	if err := createTransportFleetAndRoutes(ctx); err != nil {
		return err
	}
	if err := createTransportTimetable(ctx); err != nil {
		return err
	}
	if err := createTransportRuns(ctx); err != nil {
		return err
	}
	return createTransportLegs(ctx)
}

func createTransportFleetAndRoutes(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table transport_vehicles (
			id bigint generated always as identity primary key,
			property_id bigint not null references properties(id),
			mode varchar(10) not null check (mode in ('boat', 'road')),
			name varchar(60) not null,
			registration varchar(30),
			seats integer check (seats is null or seats > 0),
			active boolean not null default true,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (property_id, id)
		);
		create unique index transport_vehicles_name on transport_vehicles(property_id, mode, lower(name));

		create table transport_crew (
			id bigint generated always as identity primary key,
			property_id bigint not null references properties(id),
			name varchar(60) not null,
			phone varchar(30),
			works_for varchar(60),
			active boolean not null default true,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (property_id, id)
		);
		create unique index transport_crew_name on transport_crew(property_id, lower(name));

		alter table charge_items add unique (property_id, id);

		create table transport_routes (
			id bigint generated always as identity primary key,
			property_id bigint not null references properties(id),
			mode varchar(10) not null check (mode in ('boat', 'road')),
			name varchar(60) not null,
			place varchar(120) not null,
			minutes integer check (minutes is null or minutes between 1 and 1440),
			seats integer check (seats is null or seats > 0),
			per_person_charge_item_id bigint,
			private_charge_item_id bigint,
			default_vehicle_id bigint,
			active boolean not null default true,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (property_id, id),
			foreign key (property_id, per_person_charge_item_id) references charge_items(property_id, id),
			foreign key (property_id, private_charge_item_id) references charge_items(property_id, id),
			foreign key (property_id, default_vehicle_id) references transport_vehicles(property_id, id)
		);
		create unique index transport_routes_name on transport_routes(property_id, mode, lower(name));

	`)
	return err
}

func createTransportTimetable(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table transport_departures (
			id bigint generated always as identity primary key,
			property_id bigint not null references properties(id),
			route_id bigint not null,
			direction varchar(3) not null check (direction in ('in', 'out')),
			leaves_at varchar(5) not null check (leaves_at `+transportClock+`),
			arrives_at varchar(5) not null check (arrives_at `+transportClock+`),
			pickup_point varchar(150),
			seats integer check (seats is null or seats > 0),
			charge_item_id bigint,
			default_vehicle_id bigint,
			active boolean not null default true,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (property_id, id),
			unique (route_id, direction, leaves_at),
			check (arrives_at > leaves_at),
			foreign key (property_id, route_id) references transport_routes(property_id, id),
			foreign key (property_id, charge_item_id) references charge_items(property_id, id),
			foreign key (property_id, default_vehicle_id) references transport_vehicles(property_id, id)
		);

		create table transport_departure_crew (
			property_id bigint not null,
			departure_id bigint not null,
			crew_id bigint not null,
			in_charge boolean not null default false,
			primary key (departure_id, crew_id),
			foreign key (property_id, departure_id) references transport_departures(property_id, id) on delete cascade,
			foreign key (property_id, crew_id) references transport_crew(property_id, id)
		);
		create unique index transport_departure_crew_in_charge on transport_departure_crew(departure_id) where in_charge;
	`)
	return err
}

func createTransportRuns(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table transport_runs (
			id bigint generated always as identity primary key,
			property_id bigint not null references properties(id),
			mode varchar(10) not null check (mode in ('boat', 'road')),
			date date not null,
			kind varchar(10) not null check (kind in ('guests', 'job')),
			direction varchar(3) check (direction in ('in', 'out')),
			departure_id bigint,
			leaves_at varchar(5) check (leaves_at `+transportClock+`),
			arrives_at varchar(5) check (arrives_at `+transportClock+`),
			pickup_point varchar(150),
			vehicle_id bigint,
			job_type varchar(20) check (job_type in ('diesel', 'linen', 'supplies', 'staff', 'maintenance', 'other')),
			note varchar(500),
			cancelled_at timestamptz,
			cancelled_by bigint references users(id) on delete set null,
			done_at timestamptz,
			done_by bigint references users(id) on delete set null,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (property_id, id),
			foreign key (property_id, departure_id) references transport_departures(property_id, id),
			foreign key (property_id, vehicle_id) references transport_vehicles(property_id, id),
			check ((kind = 'guests') = (direction is not null)),
			check ((kind = 'job') = (job_type is not null)),
			check (kind = 'guests' or departure_id is null),
			check (departure_id is not null or leaves_at is not null),
			check (arrives_at is null or leaves_at is null or arrives_at > leaves_at),
			check (done_at is null or kind = 'job'),
			check (mode = 'boat' or departure_id is null)
		);
		create index transport_runs_date on transport_runs(property_id, mode, date);
		create index transport_runs_departure on transport_runs(departure_id, date, id) where departure_id is not null;

		create table transport_run_crew (
			property_id bigint not null,
			run_id bigint not null,
			crew_id bigint not null,
			in_charge boolean not null default false,
			primary key (run_id, crew_id),
			foreign key (property_id, run_id) references transport_runs(property_id, id) on delete cascade,
			foreign key (property_id, crew_id) references transport_crew(property_id, id)
		);
		create unique index transport_run_crew_in_charge on transport_run_crew(run_id) where in_charge;

	`)
	return err
}

func createTransportLegs(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create table stay_transport_legs (
			id bigint generated always as identity primary key,
			property_id bigint not null references properties(id),
			stay_id bigint not null,
			mode varchar(10) not null check (mode in ('boat', 'road')),
			direction varchar(3) not null check (direction in ('in', 'out')),
			charge_type varchar(12) not null check (charge_type in ('per_person', 'private', 'included', 'own')),
			route_id bigint,
			departure_id bigint,
			run_id bigint,
			time varchar(5) check (time `+transportClock+`),
			flight_number varchar(10),
			bags integer check (bags is null or bags between 0 and 99),
			note varchar(255),
			ticked_at timestamptz,
			ticked_by bigint references users(id) on delete set null,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (stay_id, mode, direction),
			unique (stay_id, id),
			foreign key (property_id, stay_id) references stays(property_id, id),
			foreign key (property_id, run_id) references transport_runs(property_id, id) on delete set null (run_id),
			foreign key (property_id, route_id) references transport_routes(property_id, id),
			foreign key (property_id, departure_id) references transport_departures(property_id, id),
			constraint stay_transport_legs_charge_type check (
				(mode = 'boat' and charge_type in ('per_person', 'private', 'own'))
				or (mode = 'road' and charge_type in ('per_person', 'private', 'included'))),
			constraint stay_transport_legs_shape check (
				(mode = 'road' and route_id is not null and departure_id is null and time is not null)
				or (mode = 'boat' and flight_number is null and bags is null and (
					(charge_type = 'per_person' and departure_id is not null and route_id is null and time is null)
					or (charge_type = 'private' and departure_id is null and time is not null)
					or (charge_type = 'own' and departure_id is null and route_id is null and time is not null))))
		);
		create index stay_transport_legs_property_mode on stay_transport_legs(property_id, mode);
		create index stay_transport_legs_departure on stay_transport_legs(departure_id) where departure_id is not null;
		create index stay_transport_legs_run on stay_transport_legs(run_id) where run_id is not null;

		alter table stay_add_ons add unique (stay_id, id);
		create table stay_transport_leg_add_ons (
			stay_id bigint not null,
			leg_id bigint not null,
			stay_add_on_id bigint not null unique,
			primary key (leg_id, stay_add_on_id),
			foreign key (stay_id, leg_id) references stay_transport_legs(stay_id, id) on delete cascade,
			foreign key (stay_id, stay_add_on_id) references stay_add_ons(stay_id, id) on delete cascade
		);
	`)
	return err
}
