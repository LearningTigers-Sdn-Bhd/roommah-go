package reports

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func nightAuditPacket(ctx context.Context, property *models.Property, f Filters) ([]Section, error) {
	auditID, err := db.SelectOne[int64](ctx, `
		select a.id from night_audits a join business_dates b on b.id=a.business_date_id and b.property_id=a.property_id
		where a.property_id=? and b.date=? and b.status='closed' and a.status='completed'
	`, property.ID, f.From)
	if err != nil {
		return nil, err
	}
	sections, err := auditPacketSummary(ctx, property, f, auditID)
	if err != nil {
		return nil, err
	}
	detail, err := auditPacketDetail(ctx, property.ID, auditID)
	if err != nil {
		return nil, err
	}
	return append(sections, detail...), nil
}

func auditPacketSummary(ctx context.Context, property *models.Property, f Filters, auditID int64) ([]Section, error) {
	zone, _ := LoadPropertyLocation(ctx, property.ID)
	header, err := table(ctx, "Business date|Closed by|Trigger|Completed|Force reason", `
		select json_build_array(b.date,coalesce(closer.name,runner.name,'System'),initcap(a.trigger),
			to_char(a.completed_at at time zone ?, 'YYYY-MM-DD HH24:MI'),a.force_reason)::text
		from night_audits a join business_dates b on b.id=a.business_date_id and b.property_id=a.property_id
		left join users closer on closer.id=b.closed_by left join users runner on runner.id=a.run_by
		where a.property_id=? and a.id=?
	`, zone.String(), property.ID, auditID)
	if err != nil {
		return nil, err
	}
	header[0].Title = "Audit details"
	stats, err := table(ctx, "Business date|Available units|Occupied units|Units sold|Occupancy %|=ADR|=RevPAR|$Room revenue|Arrivals|Departures|No-shows|Guests", `
		select json_build_array(s.business_date, s.units_available, coalesce(s.units_occupied,s.units_sold), s.units_sold,
			s.occupancy, s.adr, s.revpar, s.room_revenue, s.arrivals, s.departures, s.no_shows, s.in_house_guests)::text
		from daily_statistics s where s.property_id = ? and s.business_date = ?
	`, property.ID, f.From)
	if err != nil {
		return nil, err
	}
	statistics := packetStatistics(stats[0], property.Currency)
	revenue, err := table(ctx, "Code|#Lines|$Amount", `
		select json_build_array(code_key, line_count, amount)::text from daily_revenue
		where property_id = ? and business_date = ? order by code_key
	`, property.ID, f.From)
	if err != nil {
		return nil, err
	}
	revenue[0].Title = "Revenue by code"
	payments, err := auditPacketPayments(ctx, property, f)
	if err != nil {
		return nil, err
	}
	return append(append(append(header, statistics), revenue...), payments...), nil
}

func packetStatistics(stats Section, currency string) Section {
	out := Section{Title: "Closed-date statistics", Columns: []Column{{Label: "Metric"}, {Label: "Value", Numeric: true}}, Rows: [][]string{}}
	if len(stats.Rows) == 0 {
		out.Note = "No statistics were saved for this date."
		return out
	}
	for i := 1; i < len(stats.Columns); i++ {
		column := stats.Columns[i]
		label := column.Label
		if column.Money {
			label += " (" + currency + ")"
		}
		out.Rows = append(out.Rows, []string{label, stats.Rows[0][i]})
	}
	return out
}

func auditPacketPayments(ctx context.Context, property *models.Property, f Filters) ([]Section, error) {
	sections, err := table(ctx, "Method|#Receipts|$Received|$Refunded|$Net", `
		select json_build_array(coalesce(pm.name,initcap(replace(p.method,'_',' ')),'Other'),
			count(*) filter(where l.kind='payment' and l.reversal_of_id is null),
			coalesce(-sum(l.amount) filter(where l.kind='payment'),0),
			coalesce(-sum(l.amount) filter(where l.kind='refund'),0),
			-sum(l.amount))::text
		from folios f join folio_lines l on l.folio_id=f.id
		left join payments p on p.property_id=f.property_id and p.folio_line_id=coalesce(l.reversal_of_id,l.id)
		left join payment_methods pm on pm.id=p.payment_method_id and pm.property_id=f.property_id
		where f.property_id=? and l.posting_date=? and l.kind in ('payment','refund')
		group by coalesce(pm.name,initcap(replace(p.method,'_',' ')),'Other') order by min(p.method)
	`, property.ID, f.From)
	if err != nil {
		return nil, err
	}
	sections[0].Title = "Payments by method"
	return sections, nil
}

func auditPacketDetail(ctx context.Context, propertyID, auditID int64) ([]Section, error) {
	steps, err := table(ctx, "Step|Status|#Processed|#Failed|Message", `
		select json_build_array(initcap(replace(step,'_',' ')),initcap(status),processed_count,failed_count,error_message)::text
		from night_audit_steps where property_id=? and night_audit_id=? order by id
	`, propertyID, auditID)
	if err != nil {
		return nil, err
	}
	steps[0].Title = "Audit steps"
	exceptions, err := table(ctx, "Step|Type|Reservation|Message|Status|Resolved by", `
		select json_build_array(initcap(replace(e.step,'_',' ')),initcap(replace(e.type,'_',' ')),s.reference,e.message,
			case when e.resolved_at is null then 'Open' else 'Resolved' end,u.name)::text
		from night_audit_exceptions e left join stays s on s.id=e.stay_id and s.property_id=e.property_id
		left join users u on u.id=e.resolved_by where e.property_id=? and e.night_audit_id=? order by e.id
	`, propertyID, auditID)
	if err != nil {
		return nil, err
	}
	exceptions[0].Title = "Audit exceptions"
	if len(exceptions[0].Rows) == 0 {
		exceptions[0].Note = "This audit had no exceptions."
	}
	return append(exceptions, steps...), nil
}
