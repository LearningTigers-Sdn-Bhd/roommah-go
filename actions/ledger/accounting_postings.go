package ledger

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

type AccountingPosting struct {
	Code        string
	Name        string
	AccountCode *string
	Amount      numeric.Decimal
}

func AccountingPostings(ctx context.Context, propertyID int64, postingDate date.Date) ([]AccountingPosting, error) {
	return db.Select[AccountingPosting](ctx, `
        with posting_sources as (
            select f.property_id, l.amount, l.kind,
            coalesce(t.transaction_code_id, c.transaction_code_id, pm.transaction_code_id) as catalogue_id,
            case when coalesce(original.source_type, l.source_type) = 'city_ledger' then 'direct_bill_payment'
            else case l.kind
                when 'tax' then case
                    when upper(t.code) = 'SST' or l.description ilike 'sst%' then 'sst_tax'
                    when upper(t.code) in ('TTX','TOURISM_TAX') or l.description ilike 'tourism tax%' then 'tourism_tax'
                end
                when 'payment' then case p.method
                    when 'cash' then 'cash_payment'
                    when 'card' then 'card_payment'
                    when 'bank_transfer' then 'bank_transfer_payment'
                    when 'e_wallet' then 'ewallet_payment'
                    when 'ota_collected' then 'ota_collected_payment'
                    when 'online' then 'online_payment'
                end
                when 'refund' then 'refund'
                when 'adjustment' then 'adjustment'
                when 'charge' then case
                    when l.source_type = 'stay_night' then 'unit_revenue'
                    when l.source_type = 'stay_day_use' then 'day_use_revenue'
                    when l.idempotency_key like 'booking-cancel:%:fee:%' then 'cancellation_revenue'
                    else 'fee_revenue'
                end
            end end as system_key
            from folio_lines l join folios f on f.id = l.folio_id
            left join stays s on s.id = f.stay_id and s.property_id = f.property_id
            left join folio_lines original on original.id = l.reversal_of_id and original.folio_id = l.folio_id
            left join stay_nights sn on coalesce(original.source_type, l.source_type) in ('stay_night', 'stay_night_inclusion')
                and sn.id = coalesce(original.source_id, l.source_id)
            left join stay_add_ons sa on coalesce(original.source_type, l.source_type) = 'stay_add_on'
                and sa.id = coalesce(original.source_id, l.source_id)
            left join stays source_stay on source_stay.property_id = f.property_id and source_stay.id = coalesce(sn.stay_id, sa.stay_id,
                case when coalesce(original.source_type, l.source_type) = 'stay' then coalesce(original.source_id, l.source_id) end)
            left join charge_items c on c.id = coalesce(original.charge_item_id,l.charge_item_id) and c.property_id = f.property_id
            left join taxes t on t.id = coalesce(original.tax_id,l.tax_id) and t.property_id = f.property_id
            left join payments p on p.folio_line_id = coalesce(original.id, l.id) and p.property_id = f.property_id
            left join payment_methods pm on pm.id = p.payment_method_id and pm.property_id = f.property_id
            where f.property_id = ? and l.posting_date = ? and (
                coalesce(s.test_booking, source_stay.test_booking) = false
                or (s.id is null and source_stay.id is null
                    and (coalesce(original.source_type, l.source_type) = 'city_ledger'
                        or coalesce(f.master_stay_group_id, f.third_party_stay_group_id) is not null)
                    and not exists (select 1 from stays gs where gs.property_id = f.property_id
                        and gs.stay_group_id = coalesce(f.master_stay_group_id, f.third_party_stay_group_id) and gs.test_booking
                        and not exists (select 1 from stays real_stay where real_stay.property_id = gs.property_id
                            and real_stay.stay_group_id = gs.stay_group_id and not real_stay.test_booking)))
            )
        ), resolved as (
            select coalesce(code.code, fallback.code, src.system_key, src.kind) code,
                coalesce(code.name, fallback.name, src.system_key, src.kind) name,
                coalesce(code.gl_account_code, fallback.gl_account_code) account_code, src.amount
            from posting_sources src
            left join transaction_codes code on code.id = src.catalogue_id and code.property_id = src.property_id
            left join transaction_codes fallback on code.id is null and fallback.property_id = src.property_id and fallback.system_key = src.system_key
            where coalesce(code.system_key, fallback.system_key, '') <> 'opening_balance'
        )
        select code, name, account_code, sum(amount) amount from resolved
        group by code, name, account_code having sum(amount) <> 0 order by code
    `, propertyID, postingDate)
}
