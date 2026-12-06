package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func createGuestRequests(ctx context.Context) error {
	if _, err := db.Unprepared(ctx, guestRequestTables); err != nil {
		return err
	}
	for _, pass := range []struct {
		permission models.Permission
		cleaning   bool
	}{
		{models.PermGuestRequestsView, true}, {models.PermGuestRequestsManage, false}, {models.PermGuestRequestsResolve, true},
	} {
		if _, err := db.Exec(ctx, `
			insert into role_permissions(role_id,permission)
			select id, ? from roles
			where default_role in ('owner','manager','operations') or (? and default_role='cleaning')
			on conflict do nothing
		`, pass.permission, pass.cleaning); err != nil {
			return err
		}
	}
	return nil
}

const guestRequestTables = `
	create table guest_requests (
		id bigserial primary key,
		property_id bigint not null references properties(id) on delete cascade,
		stay_id bigint references stays(id),
		unit_id bigint references units(id),
		type varchar(20) not null check(type in ('housekeeping','maintenance','complaint','other')),
		source varchar(20) not null check(source in ('in_person','phone','message','guest_app')),
		details varchar(1000) not null,
		status varchar(20) not null check(status in ('open','in_progress','resolved','cancelled')),
		assigned_to bigint references users(id) on delete set null,
		opened_by bigint references users(id) on delete set null,
		opened_at timestamptz not null,
		opened_business_date date not null,
		resolved_by bigint references users(id) on delete set null,
		resolved_at timestamptz,
		resolved_business_date date,
		resolution_note varchar(500),
		created_at timestamptz not null default now(),
		updated_at timestamptz not null default now(),
		check(stay_id is not null or unit_id is not null),
		check((status = 'resolved') = (resolved_at is not null)),
		check((resolved_at is null) = (resolved_business_date is null))
	);
	create index guest_requests_queue on guest_requests(property_id,status,opened_at desc,id desc);
	create index guest_requests_stay on guest_requests(property_id,stay_id);
	create index guest_requests_assignee on guest_requests(property_id,assigned_to);
	alter table notification_preferences drop constraint notification_preferences_notification_type_check;
	alter table notification_preferences add constraint notification_preferences_notification_type_check
		check (notification_type in (
			'booking_created', 'cleaning_assigned', 'unit_needs_maintenance',
			'pre_check_in_completed', 'night_audit_completed', 'channel_booking_received',
			'channel_booking_cancelled', 'channel_overbooking', 'channel_alert',
			'door_lock_failed', 'onboarding_reminder', 'accounting_sync_failed',
			'guest_request_opened','guest_request_assigned'
		));
`
