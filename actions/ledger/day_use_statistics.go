package ledger

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

type dayUseStats struct {
	Sold    int
	Revenue numeric.Decimal
}

func dayUseStatistics(ctx context.Context, propertyID int64, day date.Date) (dayUseStats, error) {
	return db.SelectOne[dayUseStats](ctx, `
		with scope as (select ?::bigint as property_id, ?::date as day)
		select (select count(*) from stays s join scope p on p.property_id = s.property_id
			where s.stay_type = 'day_use' and s.arrival_date = p.day and not s.test_booking
				and s.status in ('checked_in', 'checked_out')) as sold,
			(select coalesce(sum(l.amount), 0)
			from scope p join folios f on f.property_id = p.property_id and f.status <> 'voided'
			join folio_lines l on l.folio_id = f.id and l.posting_date = p.day
			left join folio_lines parent on parent.id = l.parent_line_id
			join stays s on s.property_id = p.property_id and not s.test_booking
				and s.id = case when l.source_type = 'stay_day_use' then l.source_id
					when parent.source_type = 'stay_day_use' and l.kind = 'adjustment' then parent.source_id end
			) as revenue
	`, propertyID, day)
}
