package migrations

import (
	"context"

	"go.laravel.com/db"
)

func archiveTransportAndFacilities(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table transport_routes add column archived_at timestamptz;
		alter table transport_vehicles add column archived_at timestamptz;
		alter table transport_crew add column archived_at timestamptz;
		alter table facilities add column archived_at timestamptz;
		drop index transport_routes_name, transport_vehicles_name, transport_crew_name;
		create unique index transport_routes_name on transport_routes(property_id, mode, lower(name)) where archived_at is null;
		create unique index transport_vehicles_name on transport_vehicles(property_id, mode, lower(name)) where archived_at is null;
		create unique index transport_crew_name on transport_crew(property_id, lower(name)) where archived_at is null;
	`)
	return err
}
