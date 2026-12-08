package ledger

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type AgentPaymentBooking struct {
	GroupID      int64
	Reference    string
	CompanyName  string
	ContactEmail *string
	Arrival      date.Date
	StayEnded    bool
	HasConfirmed bool
}

func AgentPaymentBookings(ctx context.Context, propertyID, afterGroupID int64) ([]AgentPaymentBooking, error) {
	return db.Select[AgentPaymentBooking](ctx, `
		select g.id as group_id, g.reference, c.name as company_name, c.contact_email,
			units.arrival, not units.active as stay_ended, units.has_confirmed
		from stay_groups g
		join companies c on c.property_id = g.property_id and c.id = g.company_id
		cross join lateral (
			select min(s.arrival_date) as arrival,
				bool_or(s.status in ('confirmed', 'checked_in')) as active,
				bool_or(s.status = 'confirmed') as has_confirmed,
				bool_or(s.status = 'checked_out') as checked_out
			from stays s where s.property_id = g.property_id and s.stay_group_id = g.id
				and s.status in ('confirmed', 'checked_in', 'checked_out')
		) units
		where g.property_id = ? and g.id > ? and g.deposit_due_at is not null
			and c.payment_schedule_enabled and not c.direct_bill_enabled
			and (units.active or (units.checked_out and exists (
				select 1 from folios f
				where f.property_id = g.property_id and f.status = 'open' and f.payer_company_id is not null
				and (f.master_stay_group_id = g.id or f.third_party_stay_group_id = g.id or exists (
					select 1 from stays s where s.property_id = f.property_id and s.id = f.stay_id and s.stay_group_id = g.id
				))
			)))
		order by g.id limit 100
	`, propertyID, afterGroupID)
}

func groupHasChannelBooking(ctx context.Context, propertyID, groupID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `
		select exists (
			select 1 from stays s
			join channel_booking_revisions r on r.property_id = s.property_id and r.stay_id = s.id
			where s.property_id = ? and s.stay_group_id = ?
		)
	`, propertyID, groupID)
}
