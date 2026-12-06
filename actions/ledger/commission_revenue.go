package ledger

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

func CommissionRevenue(ctx context.Context, propertyID int64, stayIDs []int64) (numeric.Decimal, error) {
	return db.SelectOne[numeric.Decimal](ctx, `
        with posted as (
            select l.*, tc.system_key
            from folio_lines l
            join folios f on f.id = l.folio_id
            join stays s on s.id=f.stay_id and s.property_id=f.property_id and s.free_stay_kind='standard'
            left join charge_items c on c.id = l.charge_item_id and c.property_id = f.property_id
            left join transaction_codes tc on tc.id = c.transaction_code_id and tc.property_id = f.property_id
            where f.property_id = ? and f.stay_id = any(?) and f.status <> 'voided'
        ), revenue as (
            select id from posted
            where kind = 'charge' and (
                source_type = 'stay_night' or
                system_key in ('unit_revenue','cancellation_revenue','no_show_revenue','early_departure_revenue') or
                idempotency_key like 'booking-cancel:%:fee:%'
            )
        )
        select coalesce(sum(amount), 0) from posted
        where id in (select id from revenue) or
              (kind in ('charge','adjustment') and parent_line_id in (select id from revenue)) or
              (kind in ('charge','adjustment') and reversal_of_id in (select id from revenue))
    `, propertyID, stayIDs)
}
