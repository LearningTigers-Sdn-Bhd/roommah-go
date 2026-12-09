package reports

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

type PerformanceLeadBucket struct {
	Label string `json:"label"`
	Units int    `json:"units"`
	Share int    `json:"share"`
}

type PerformanceLeadTime struct {
	HasArrivals bool                    `json:"-"`
	Units       int                     `json:"units"`
	Average     *numeric.Decimal        `json:"average"`
	Previous    *numeric.Decimal        `json:"previous"`
	Change      *numeric.Decimal        `json:"change"`
	Buckets     []PerformanceLeadBucket `json:"buckets"`
}

type performanceLeadRow struct {
	Arrivals int             `db:"arrivals"`
	Units    int             `db:"units"`
	Average  numeric.Decimal `db:"average"`
	SameDay  int             `db:"same_day"`
	Week     int             `db:"week"`
	Month    int             `db:"month"`
	Longer   int             `db:"longer"`
}

func performanceLeadTimes(ctx context.Context, prop *models.Property, period PerformancePeriod) (PerformanceLeadTime, error) {
	rows, err := db.Select[performanceLeadRow](ctx, performanceLeadQuery,
		period.From, period.To, period.PreviousFrom, period.PreviousTo, prop.ID)
	if err != nil {
		return PerformanceLeadTime{}, err
	}
	current, previous := rows[0], rows[1]
	out := PerformanceLeadTime{HasArrivals: current.Arrivals > 0, Units: current.Units}
	if current.Units > 0 {
		out.Average = new(current.Average.Round(0))
		if previous.Units > 0 {
			out.Previous = new(previous.Average.Round(0))
			out.Change = new(current.Average.Sub(previous.Average).Round(2))
		}
	}
	counts := []int{current.SameDay, current.Week, current.Month, current.Longer}
	shares := performanceShares(counts, current.Units)
	for i, label := range []string{"Same day", "1–7 days", "8–30 days", "31+ days"} {
		out.Buckets = append(out.Buckets, PerformanceLeadBucket{label, counts[i], shares[i]})
	}
	return out, nil
}

const performanceLeadQuery = `
	with periods(id, first, last) as (values (0, ?::date, ?::date), (1, ?::date, ?::date)),
	property as (
		select p.id, coalesce(ps.time_zone, 'Asia/Kuala_Lumpur') as zone
		from (values (?::bigint)) p(id) left join property_settings ps on ps.property_id = p.id
	), leads as (
		select p.id as period_id, s.id,
			case when s.id is not null and b.type is distinct from 'walk_in'
				then greatest(s.arrival_date - (coalesce(g.created_at, s.created_at) at time zone prop.zone)::date, 0)
			end as days
		from periods p cross join property prop
		left join stays s on s.property_id = prop.id and s.arrival_date between p.first and p.last
			and not s.test_booking and s.status in ('confirmed', 'checked_in', 'checked_out')
		left join stay_groups g on g.id = s.stay_group_id and g.property_id = prop.id
		left join booking_sources b on b.id = coalesce(s.booking_source_id, g.booking_source_id) and b.property_id = prop.id
	)
	select count(id) as arrivals, count(days) as units, coalesce(avg(days), 0) as average,
		count(*) filter(where days = 0) as same_day, count(*) filter(where days between 1 and 7) as week,
		count(*) filter(where days between 8 and 30) as month, count(*) filter(where days > 30) as longer
	from leads group by period_id order by period_id
`
