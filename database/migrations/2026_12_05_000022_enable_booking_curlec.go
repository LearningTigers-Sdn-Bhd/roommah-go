package migrations

import (
	"context"

	"go.laravel.com/db"
)

func enableBookingCurlec(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		alter table stays add column test_booking boolean not null default false;
 alter table booking_holds add column accepted_nights jsonb;
		alter table gateway_payments
			drop constraint gateway_payments_mode_check,
			alter column stay_id drop not null,
			add column booking_hold_id bigint references booking_holds(id),
			add check (stay_id is not null or booking_hold_id is not null),
			add check (mode in ('test', 'live'));
		create unique index gateway_payments_booking_hold_open_idx
			on gateway_payments (booking_hold_id) where booking_hold_id is not null and status = 'created';
		alter table gateway_events
			drop constraint gateway_events_mode_check,
			drop constraint gateway_events_event_id_key,
			add check (mode in ('test', 'live')),
			add unique (gateway_account, mode, event_id);
	`)
	return err
}
