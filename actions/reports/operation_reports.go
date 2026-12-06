package reports

import (
	"context"

	"app/models"
)

func houseStatus(ctx context.Context, property *models.Property, f Filters) ([]Section, error) {
	return table(ctx, "Unit|Type|Occupancy|Cleaning|#Arrivals|#Departures|Block", `
		with property_today as (select ?::bigint as id, ?::date as day),
		movements as (
			select s.unit_id, count(*) filter(where s.arrival_date = p.day) as arrivals,
				count(*) filter(where s.departure_date = p.day) as departures
			from stays s join property_today p on p.id = s.property_id
			where s.status in ('confirmed','checked_in','checked_out') and not s.test_booking
				and (s.arrival_date = p.day or s.departure_date = p.day)
			group by s.unit_id
		),
		occupied as (
			select n.unit_id from property_today p join stays s on s.property_id = p.id
			join stay_nights n on n.stay_id = s.id and n.date = p.day
			where s.status in ('confirmed','checked_in','checked_out') and not s.test_booking group by n.unit_id
		),
		blocked as (
			select b.unit_id, string_agg(distinct initcap(replace(b.reason, '_', ' ')), ', ') as reason
			from unit_blocks b join property_today p on p.id = b.property_id and p.day between b.starts_on and b.ends_on
			where b.completed_at is null group by b.unit_id
		)
		select json_build_array(u.name, ut.name, case when b.unit_id is not null then 'Blocked'
			when o.unit_id is not null then 'Occupied' else 'Vacant' end,
			initcap(u.housekeeping_status), coalesce(m.arrivals, 0), coalesce(m.departures, 0), b.reason)::text
		from units u join property_today p on p.id = u.property_id
		join unit_types ut on ut.id = u.unit_type_id and ut.property_id = u.property_id
		left join movements m on m.unit_id = u.id left join occupied o on o.unit_id = u.id
		left join blocked b on b.unit_id = u.id where u.archived_at is null order by u.position, u.name, u.id
	`, property.ID, f.From)
}

func housekeepingTasks(ctx context.Context, property *models.Property, f Filters) ([]Section, error) {
	return table(ctx, "Scheduled|Unit|Reservation|Task status|Assigned to|Priority|Maintenance|Notes", `
		select json_build_array(t.scheduled_date, u.name, s.reference,
			case when t.status = 'pending' then 'Dirty' else initcap(replace(t.status, '_', ' ')) end,
			a.name, case when t.is_priority then 'Yes' end,
			case when t.needs_maintenance then 'Yes' end, t.remark)::text
		from cleaning_tasks t join units u on u.id = t.unit_id and u.property_id = t.property_id
		left join stays s on s.id = t.stay_id and s.property_id = t.property_id
		left join users a on a.id = t.assigned_to
		where t.property_id = ? and t.scheduled_date = ? order by t.is_priority desc, u.position, u.name, t.id
	`, property.ID, f.From)
}

func activityReport(kind string) func(context.Context, *models.Property, Filters) ([]Section, error) {
	return func(ctx context.Context, property *models.Property, f Filters) ([]Section, error) {
		zone, from, to := timestampRange(ctx, property.ID, f)
		if kind == "housekeeping-log" {
			return table(ctx, "Time|Unit|Staff|Event|Status", `
				select json_build_array(to_char(a.created_at at time zone ?, 'YYYY-MM-DD HH24:MI'), u.name,
					coalesce(s.name, 'System'), a.event, a.properties->>'to')::text
				from activity_logs a
				join cleaning_tasks t on t.id = a.subject_id and t.property_id = a.property_id
				join units u on u.id = t.unit_id and u.property_id = t.property_id
				left join users s on s.id = a.causer_id
				where a.property_id = ? and a.subject_type = 'cleaning_task'
					and a.created_at >= ? and a.created_at < ?
				order by a.created_at desc, a.id desc
			`, zone, property.ID, from, to)
		}
		return table(ctx, "Time|Recorded by|Record|ID|Event", `
			select json_build_array(to_char(a.created_at at time zone ?, 'YYYY-MM-DD HH24:MI'),
				coalesce(u.name, case when a.causer_id is null then 'System' else 'Unknown user' end),
				a.subject_type, a.subject_id, a.event)::text
			from activity_logs a left join users u on u.id = a.causer_id
			where a.property_id = ? and a.created_at >= ? and a.created_at < ?
				and (? = '' or strpos(lower(a.event), lower(?)) > 0)
			order by a.created_at desc, a.id desc
		`, zone, property.ID, from, to, f.Search, f.Search)
	}
}

func nightAuditHistory(ctx context.Context, property *models.Property, f Filters) ([]Section, error) {
	zone, _, _ := timestampRange(ctx, property.ID, f)
	return table(ctx, "Business date|Status|Trigger|Started|Completed|Run by|Forced|Units sold|$Room revenue", `
		select json_build_array(b.date, initcap(a.status), initcap(a.trigger),
			to_char(a.started_at at time zone ?, 'YYYY-MM-DD HH24:MI'),
			to_char(a.completed_at at time zone ?, 'YYYY-MM-DD HH24:MI'),
			coalesce(u.name, 'System'), case when a.forced then 'Yes' end, s.units_sold, s.room_revenue)::text
		from business_dates b join night_audits a on a.business_date_id = b.id and a.property_id = b.property_id
		left join daily_statistics s on s.property_id = b.property_id and s.business_date = b.date and a.status = 'completed'
		left join users u on u.id = a.run_by
		where b.property_id = ? and b.date between ? and ? order by b.date desc, a.id desc
	`, zone, zone, property.ID, f.From, f.To)
}
