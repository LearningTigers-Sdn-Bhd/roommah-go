package reports

import (
	"context"

	"app/models"
)

const reportLedger = `
	with ledger as (
		select fl.*, f.number, f.property_id,
			coalesce(s.reference, e.number, '') as reference,
			coalesce(g.name, fc.name, fg.name, ec.name, eg.name, '') as guest,
			coalesce(tax_code.code, t.code, tc.code, discount_code.code, payment_code.code, unit_revenue.code,
				case when fl.kind = 'tax' then 'TAX' when fl.source_type = 'stay_night' then 'UNIT'
				when fl.kind = 'payment' then 'PAYMENT' when fl.kind = 'refund' then 'REFUND' else 'MANUAL' end) as code,
			coalesce(tax_code.name, t.name, tc.name, discount_code.name, payment_code.name, unit_revenue.name) as code_name
		from folios f join folio_lines fl on fl.folio_id = f.id
		left join stays s on s.id = f.stay_id and s.property_id = f.property_id
		left join guests g on g.id = s.guest_id and g.property_id = f.property_id
		left join events e on e.id = f.event_id and e.property_id = f.property_id
		left join guests eg on eg.id = e.payer_guest_id and eg.property_id = f.property_id
		left join companies ec on ec.id = e.payer_company_id and ec.property_id = f.property_id
		left join guests fg on fg.id = f.payer_guest_id and fg.property_id = f.property_id
		left join companies fc on fc.id = f.payer_company_id and fc.property_id = f.property_id
		left join charge_items ci on ci.id = fl.charge_item_id and ci.property_id = f.property_id
		left join transaction_codes tc on tc.id = ci.transaction_code_id and tc.property_id = f.property_id
		left join taxes t on t.id = fl.tax_id and t.property_id = f.property_id
		left join transaction_codes tax_code on tax_code.id = t.transaction_code_id and tax_code.property_id = f.property_id
		left join discounts dsc on fl.source_type = 'discount' and dsc.id = fl.source_id and dsc.property_id = f.property_id
		left join transaction_codes discount_code on discount_code.id = dsc.transaction_code_id and discount_code.property_id = f.property_id
		left join payments p on p.folio_line_id = fl.id and p.property_id = f.property_id and fl.kind = 'payment'
		left join payment_methods pm on pm.id = p.payment_method_id and pm.property_id = f.property_id
		left join transaction_codes payment_code on payment_code.id = pm.transaction_code_id and payment_code.property_id = f.property_id
		left join transaction_codes unit_revenue on unit_revenue.property_id = f.property_id
			and unit_revenue.system_key = case fl.source_type when 'stay_night' then 'unit_revenue' when 'stay_day_use' then 'day_use_revenue' end
   and fl.kind = 'charge'
		where f.property_id = ? and f.status <> 'voided' and (s.id is null or not s.test_booking) and fl.posting_date between ? and ?
	)
`

func ledgerLines(chargesOnly bool) func(context.Context, *models.Property, Filters) ([]Section, error) {
	return func(ctx context.Context, property *models.Property, f Filters) ([]Section, error) {
		query := reportLedger + `select json_build_array(l.posting_date, l.number, l.reference, l.guest, l.code,
			l.description, initcap(l.kind), u.name, l.amount)::text
			from ledger l left join users u on u.id = l.user_id where true`
		if chargesOnly {
			query += " and l.kind in ('charge', 'tax')"
		}
		return table(ctx, "Posting date|Folio|Reservation|Guest|Code|Description|Kind|Staff|$Amount",
			query+` and (? = '' or l.code = ?) order by l.posting_date, l.id`, property.ID, f.From, f.To, f.Code, f.Code)
	}
}

func ledgerSummary(kind string) func(context.Context, *models.Property, Filters) ([]Section, error) {
	return func(ctx context.Context, property *models.Property, f Filters) ([]Section, error) {
		period := "l.posting_date"
		if f.Group == "month" {
			period = "date_trunc('month', l.posting_date)::date"
		}
		if kind == "daily-revenue" {
			return table(ctx, "Period|$Room revenue|$Other charges|$Tax|$Total", reportLedger+`
				select json_build_array(`+period+`,
					coalesce(sum(amount) filter(where kind = 'charge' and source_type = 'stay_night'), 0),
					coalesce(sum(amount) filter(where kind = 'charge' and source_type is distinct from 'stay_night'), 0),
					coalesce(sum(amount) filter(where kind = 'tax'), 0), sum(amount))::text
				from ledger l where kind in ('charge','tax') group by `+period+` order by `+period,
				property.ID, f.From, f.To)
		}
		filter := "l.kind in ('charge','tax')"
		if kind == "tax" {
			filter = "l.kind = 'tax'"
		}
		return table(ctx, "Period|Code|Name|#Lines|$Amount", reportLedger+`
			select json_build_array(`+period+`, code, code_name, count(*), sum(amount))::text
			from ledger l where `+filter+` group by `+period+`, code, code_name order by `+period+`, code, code_name`,
			property.ID, f.From, f.To)
	}
}

func balances(credits bool) func(context.Context, *models.Property, Filters) ([]Section, error) {
	return func(ctx context.Context, property *models.Property, f Filters) ([]Section, error) {
		_, _, cutoff := timestampRange(ctx, property.ID, f)
		operator := ">"
		amount := "balance"
		if credits {
			operator, amount = "<", "-balance"
		}
		return table(ctx, "Folio|Reservation|Guest|Status|$Balance", `
			with balances as (
				select f.id, f.number, coalesce(s.reference, e.number, '') as reference,
					coalesce(g.name, fc.name, fg.name, ec.name, eg.name, '') as name, f.status, sum(l.amount) as balance
				from folios f join folio_lines l on l.folio_id = f.id
				left join stays s on s.id = f.stay_id and s.property_id = f.property_id
				left join guests g on g.id = s.guest_id and g.property_id = f.property_id
				left join events e on e.id = f.event_id and e.property_id = f.property_id
				left join guests eg on eg.id = e.payer_guest_id and eg.property_id = f.property_id
				left join companies ec on ec.id = e.payer_company_id and ec.property_id = f.property_id
				left join guests fg on fg.id = f.payer_guest_id and fg.property_id = f.property_id
				left join companies fc on fc.id = f.payer_company_id and fc.property_id = f.property_id
				where f.property_id = ? and (f.voided_at is null or f.voided_at >= ?) and l.posting_date <= ? and (s.id is null or not s.test_booking)
				group by f.id, s.reference, e.number, g.name, fc.name, fg.name, ec.name, eg.name
			)
			select json_build_array(number, reference, name, initcap(status), `+amount+`)::text
			from balances where balance `+operator+` 0 order by abs(balance) desc, id
		`, property.ID, cutoff, f.To)
	}
}

func paymentReport(ctx context.Context, property *models.Property, f Filters) ([]Section, error) {
	const query = `
		with payments_in_range as (
			select p.id, p.received_on, coalesce(p.receipt_number, p.refund_number) as document, f.number,
				coalesce(pm.name, initcap(replace(p.method,'_', ' '))) as method,
				p.received_by, u.name as staff,
				case when p.voided then 'Voided' else initcap(p.status) end as status,
				case when p.refund_of_id is null then abs(p.amount) else -abs(p.amount) end as amount
			from payments p join folios f on f.id = p.folio_id and f.property_id = p.property_id
			left join stays s on s.id = f.stay_id and s.property_id = f.property_id
			left join payment_methods pm on pm.id = p.payment_method_id and pm.property_id = p.property_id
			left join users u on u.id = p.received_by
			where p.property_id = ? and p.received_on between ? and ?
				and (s.id is null or not s.test_booking)
				and (not ?::boolean or p.refund_of_id is not null)
				and (?::bigint = 0 or p.received_by = ?)
		)
	`
	args := []any{property.ID, f.From, f.To, f.Refunds, f.Staff, f.Staff}
	sections, err := table(ctx, "Posted on|Receipt / refund|Folio|Method|Staff|Status|=Amount", query+`
		select json_build_array(received_on, document, number, method, coalesce(staff, 'Online'), status, amount)::text
		from payments_in_range order by received_on, id
	`, args...)
	if err != nil {
		return nil, err
	}
	breakdown, err := paymentBreakdown(ctx, query, args, f.Group == "staff")
	if err != nil {
		return nil, err
	}
	return append(sections, breakdown...), nil
}

func paymentBreakdown(ctx context.Context, query string, args []any, staff bool) ([]Section, error) {
	fields, grouping, columns, title := "method", "method", "Method", "Totals by method"
	filter := "status = 'Completed'"
	if staff {
		fields, grouping, columns, title = "staff, method", "received_by, staff, method", "Staff|Method", "Totals by staff"
		filter += " and received_by is not null"
	}
	breakdown, err := table(ctx, columns+"|#Count|$In|$Out|$Net", query+`select json_build_array(`+fields+`, count(*),
		coalesce(sum(amount) filter(where amount >= 0), 0), coalesce(sum(amount) filter(where amount < 0), 0), sum(amount))::text
		from payments_in_range where `+filter+` group by `+grouping+` order by `+fields, args...)
	if err != nil {
		return nil, err
	}
	breakdown[0].Title = title
	return breakdown, nil
}
