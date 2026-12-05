package ledger

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

type EInvoiceLine struct {
	ID           int64
	ParentLineID *int64
	Kind         string
	Description  string
	Amount       numeric.Decimal
	TaxCode      *string
	RateType     *string
	Rate         *numeric.Decimal
}

func EInvoiceLines(ctx context.Context, propertyID, folioID int64) ([]EInvoiceLine, error) {
	return db.Select[EInvoiceLine](ctx, `
        select l.id, l.parent_line_id, l.kind, l.description, l.amount,
        coalesce(t.code, case
            when l.idempotency_key like '%:tourism:%' then 'TTX'
            when l.idempotency_key like '%:tax:%' and l.description ilike 'sst%' then 'SST'
        end) tax_code,
        t.rate_type, t.rate
        from folio_lines l join folios f on f.id = l.folio_id
        left join taxes t on t.id = l.tax_id and t.property_id = f.property_id
        where f.property_id = ? and f.id = ? and f.status = 'closed'
        and l.kind in ('charge','tax','adjustment') and l.reversal_of_id is null
        and not exists (select 1 from folio_lines r where r.folio_id = f.id and r.reversal_of_id = l.id)
        order by l.id
    `, propertyID, folioID)
}
